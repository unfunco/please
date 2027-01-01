// SPDX-FileCopyrightText: 2026 Daniel Morris <daniel@honestempire.com>
// SPDX-License-Identifier: MIT

//go:build unix

package cmd

import (
	"errors"
	"os"
	"os/exec"
	"syscall"
	"time"

	"github.com/charmbracelet/x/term"
)

func runProcess(proc *exec.Cmd) error {
	// A shell reading from the terminal must stay in its foreground group.
	if in, ok := proc.Stdin.(term.File); ok && term.IsTerminal(in.Fd()) {
		return proc.Run()
	}

	var deadline time.Time
	proc.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	proc.Cancel = func() error {
		deadline = time.Now().Add(proc.WaitDelay)
		err := syscall.Kill(-proc.Process.Pid, syscall.SIGTERM)
		if errors.Is(err, syscall.ESRCH) {
			deadline = time.Time{}
			return os.ErrProcessDone
		}
		return err
	}
	err := proc.Run()
	if deadline.IsZero() && !errors.Is(err, exec.ErrWaitDelay) {
		return err
	}

	// The shell can exit before its children finish handling SIGTERM.
	// Give them the rest of the same grace period, not a second one.
	group := -proc.Process.Pid
	for time.Now().Before(deadline) {
		if errors.Is(syscall.Kill(group, 0), syscall.ESRCH) {
			return err
		}
		time.Sleep(10 * time.Millisecond)
	}
	_ = syscall.Kill(group, syscall.SIGKILL)
	return err
}
