// SPDX-FileCopyrightText: 2026 Daniel Morris <daniel@honestempire.com>
// SPDX-License-Identifier: MIT

//go:build unix

package main

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/creack/pty"
)

func TestCLI(t *testing.T) {
	binary := filepath.Join(t.TempDir(), "please")
	build := exec.CommandContext(t.Context(), "go", "build", "-o", binary, ".")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("building please: %v\n%s", err, out)
	}

	command := func(t *testing.T, tasks string, args ...string) *exec.Cmd {
		t.Helper()
		ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
		t.Cleanup(cancel)
		cmd := exec.CommandContext(ctx, binary, args...)
		cmd.Dir = t.TempDir()
		cmd.Env = append(cmd.Environ(), "TERM=xterm", "NO_COLOR=1")
		if err := os.WriteFile(filepath.Join(cmd.Dir, "please.yaml"), []byte(tasks), 0o600); err != nil {
			t.Fatal(err)
		}
		return cmd
	}

	t.Run("exit status", func(t *testing.T) {
		const tasks = `tasks:
  build:
    steps:
    - exec: echo output
    - exec: exit 7
    - exec: echo skipped
`
		cmd := command(t, tasks, "build")
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		out, err := cmd.Output()
		var exit *exec.ExitError
		if !errors.As(err, &exit) || exit.ExitCode() != 1 || string(out) != "output\n" ||
			!strings.Contains(stderr.String(), "please build: step 2: exit status 7") {
			t.Fatalf("stdout %q, stderr %q, error %v", out, stderr.String(), err)
		}
	})

	for _, sig := range []os.Signal{os.Interrupt, syscall.SIGTERM} {
		t.Run(sig.String(), func(t *testing.T) {
			const tasks = `tasks:
  watch:
    steps:
    - exec: |
        trap 'echo stopped; exit 0' TERM
        sleep 5 &
        echo ready
        wait
    - exec: echo skipped
`
			cmd := command(t, tasks, "watch")
			stdout, err := cmd.StdoutPipe()
			if err != nil {
				t.Fatal(err)
			}
			if err := cmd.Start(); err != nil {
				t.Fatal(err)
			}
			// Wait for the shell to install its trap before signalling please.
			r := bufio.NewReader(stdout)
			if line, err := r.ReadString('\n'); err != nil || line != "ready\n" {
				t.Errorf("expected readiness, got %q, %v", line, err)
			} else if err := cmd.Process.Signal(sig); err != nil {
				t.Error(err)
			}
			out, readErr := io.ReadAll(r)
			err = cmd.Wait()
			var exit *exec.ExitError
			if !errors.As(err, &exit) || exit.ExitCode() != 1 || readErr != nil || string(out) != "stopped\n" {
				t.Fatalf("after %v: stdout %q, read error %v, exit error %v", sig, out, readErr, err)
			}
		})
	}

	for _, tt := range []struct {
		name string
		args []string
		want string
	}{
		{"spinner", []string{"prompt"}, "pipe:hello"},
		{"direct terminal", []string{"prompt", "--no-progress"}, "tty:hello"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			const tasks = `tasks:
  prompt:
    steps:
    - name: Read input
      exec: |
        test -t 0 || exit 1
        read -r word
        if test -t 1 && test -t 2; then echo "tty:$word"; else echo "pipe:$word"; fi
`
			cmd := command(t, tasks, tt.args...)
			terminal, err := pty.StartWithSize(cmd, &pty.Winsize{Rows: 24, Cols: 80})
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = terminal.Close() }()
			if _, err := io.WriteString(terminal, "hello\n"); err != nil {
				t.Error(err)
			}
			out, readErr := io.ReadAll(terminal)
			// Linux returns EIO rather than EOF when the last slave closes.
			if readErr != nil && !errors.Is(readErr, syscall.EIO) {
				t.Error(readErr)
			}
			if err := cmd.Wait(); err != nil || !strings.Contains(string(out), tt.want) {
				t.Fatalf("terminal output %q, error %v", out, err)
			}
		})
	}
}
