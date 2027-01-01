// SPDX-FileCopyrightText: 2026 Daniel Morris <daniel@honestempire.com>
// SPDX-License-Identifier: MIT

package cmd

import (
	"cmp"
	"errors"
	"fmt"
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

func (t groupTask) commandPath(cmd *cobra.Command) string {
	return strings.Join(append([]string{cmd.CommandPath()}, t.path...), " ")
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
func runAll(cmd *cobra.Command, dir string, task config.Task, jobs int, noProgress bool) error {
	tasks := collect(nil, task)
	if len(tasks) == 0 {
		return fmt.Errorf("%s: no tasks have steps", cmd.CommandPath())
	}

	ctx := cmd.Context()
	stdout, stderr := cmd.OutOrStdout(), cmd.ErrOrStderr()
	terminal := progress.Supported(stdout, stderr)

	var (
		wg       sync.WaitGroup
		printing sync.Mutex
		errs     = make([]error, len(tasks), len(tasks)+1)
		slots    = make(chan struct{}, min(jobs, len(tasks)))
	)
schedule:
	for i, t := range tasks {
		select {
		case <-ctx.Done():
			break schedule
		case slots <- struct{}{}:
		}
		// Cancellation and a newly available slot can arrive together.
		if ctx.Err() != nil {
			<-slots
			break
		}
		wg.Go(func() {
			defer func() { <-slots }()

			var rec recorder
			defer rec.close()
			out := recordedStream{rec: &rec}
			errOut := recordedStream{rec: &rec, stderr: true}
			if terminal {
				// Give os/exec one pipe so the terminal sees writes in order.
				out = errOut
			}
			commandPath := t.commandPath(cmd)
			errs[i] = runSteps(ctx, commandPath, dir, t.steps, streams{
				out: out,
				err: errOut,
			})

			printing.Lock()
			defer printing.Unlock()
			if !noProgress {
				label := cmp.Or(strings.Join(t.path, "/"), cmd.Name())
				if err := progress.Report(stderr, label, errs[i] == nil); err != nil {
					errs[i] = errors.Join(errs[i], fmt.Errorf("%s: report status: %w", commandPath, err))
				}
			}
			if err := rec.replay(stdout, stderr); err != nil {
				errs[i] = errors.Join(errs[i], fmt.Errorf("%s: replay output: %w", commandPath, err))
			}
		})
	}
	wg.Wait()
	return errors.Join(append(errs, ctx.Err())...)
}
