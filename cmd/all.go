// SPDX-FileCopyrightText: 2026 Daniel Morris <daniel@honestempire.com>
// SPDX-License-Identifier: MIT

package cmd

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"
	"sync"

	"github.com/spf13/cobra"
	"github.com/unfunco/please/internal/config"
	"github.com/unfunco/please/internal/progress"
)

type groupTask struct {
	path  []string
	steps []*config.Step
}

// collect returns task and everything nested within it that has steps. The
// path of task itself is path.
func collect(path []string, task config.Task) []groupTask {
	var found []groupTask
	if len(task.Steps) > 0 {
		found = append(found, groupTask{path, task.Steps})
	}
	for _, name := range slices.Sorted(maps.Keys(task.Tasks)) {
		found = append(found, collect(append(slices.Clip(path), name), task.Tasks[name])...)
	}
	return found
}

// runAll runs up to jobs tasks at once. A failure doesn't stop other tasks.
func runAll(cmd *cobra.Command, dir string, task config.Task, jobs int) error {
	if jobs < 1 {
		return errors.New("--jobs must be at least 1")
	}
	tasks := collect(nil, task)
	if len(tasks) == 0 {
		return fmt.Errorf("%s: no tasks have steps", cmd.CommandPath())
	}

	stdout, stderr := cmd.OutOrStdout(), cmd.ErrOrStderr()
	if progress.Supported(stdout, stderr) {
		// Sharing a stream keeps a task's output in the order it was written.
		stdout = stderr
	}

	var (
		wg       sync.WaitGroup
		printing sync.Mutex
		errs     = make([]error, len(tasks))
		slots    = make(chan struct{}, min(jobs, len(tasks)))
	)
	for i, t := range tasks {
		slots <- struct{}{}
		wg.Go(func() {
			defer func() { <-slots }()

			var rec recorder
			commandPath := strings.Join(append([]string{cmd.CommandPath()}, t.path...), " ")
			errs[i] = runSteps(cmd.Context(), commandPath, dir, t.steps, streams{
				out: recordedStream{&rec, stdout},
				err: recordedStream{&rec, stderr},
			})

			printing.Lock()
			defer printing.Unlock()
			progress.Report(stderr, cmp.Or(strings.Join(t.path, "/"), cmd.Name()), errs[i] == nil)
			rec.replay(stderr)
		})
	}
	wg.Wait()
	return errors.Join(errs...)
}

// recorder holds a task's output until it can be printed without mixing with
// the output of other tasks.
type recorder struct {
	mu     sync.Mutex
	writes []recordedWrite
}

type recordedWrite struct {
	dst  io.Writer
	data []byte
}

type recordedStream struct {
	rec *recorder
	dst io.Writer
}

func (s recordedStream) Write(p []byte) (int, error) {
	s.rec.mu.Lock()
	defer s.rec.mu.Unlock()
	s.rec.writes = append(s.rec.writes, recordedWrite{s.dst, bytes.Clone(p)})
	return len(p), nil
}

// replay prints the recorded output, ending an unfinished line on stderr so
// that stdout is left as the task wrote it.
func (r *recorder) replay(stderr io.Writer) {
	for _, w := range r.writes {
		_, _ = w.dst.Write(w.data)
	}
	if n := len(r.writes); n > 0 && !bytes.HasSuffix(r.writes[n-1].data, []byte("\n")) {
		_, _ = io.WriteString(stderr, "\n")
	}
}
