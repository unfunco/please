// SPDX-FileCopyrightText: 2026 Daniel Morris <daniel@honestempire.com>
// SPDX-License-Identifier: MIT

//go:build unix

package cmd

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/unfunco/please/internal/config"
)

type cancelOnWrite struct {
	out    bytes.Buffer
	cancel context.CancelFunc
}

func (w *cancelOnWrite) Write(p []byte) (int, error) {
	w.cancel()
	return w.out.Write(p)
}

func TestCancelProcessGroup(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	out := &cancelOnWrite{cancel: cancel}
	dir := t.TempDir()
	// Cancel when the grandchild is ready. Close its pipes before cleanup so
	// waiting for EOF alone isn't enough to let the trap finish.
	step := &config.Step{Exec: `sh -c '
		trap "exec >/dev/null 2>&1; touch stopped; exit 0" TERM
		sleep 5 &
		echo ready
		wait
	' & wait`}
	if err := runStep(ctx, dir, step, streams{out: out, err: io.Discard}); err == nil {
		t.Fatal("expected cancellation")
	}
	if _, err := os.Stat(filepath.Join(dir, "stopped")); err != nil {
		t.Fatalf("grandchild did not finish cleanup: %v", err)
	}
}

func TestInheritedOutputPipe(t *testing.T) {
	step := &config.Step{Exec: "sleep 5 &"}
	err := runStep(t.Context(), t.TempDir(), step, streams{out: io.Discard, err: io.Discard})
	if !errors.Is(err, exec.ErrWaitDelay) {
		t.Fatalf("expected a timeout waiting for inherited pipes, got %v", err)
	}
}

func TestCancelQueuedTasks(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	status := &cancelOnWrite{cancel: cancel}
	cmd := &cobra.Command{Use: "please"}
	cmd.SetContext(ctx)
	cmd.SetOut(io.Discard)
	cmd.SetErr(status)
	tasks := config.Task{Tasks: map[string]config.Task{
		"first":  {Steps: []*config.Step{{Exec: "true"}}},
		"queued": {Steps: []*config.Step{{Exec: "true"}}},
	}}
	err := runAll(cmd, t.TempDir(), tasks, 1, false)
	if !errors.Is(err, context.Canceled) || strings.Contains(status.out.String(), "queued") {
		t.Fatalf("status %q, error %v", status.out.String(), err)
	}
}
