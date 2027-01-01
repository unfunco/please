// SPDX-FileCopyrightText: 2026 Daniel Morris <daniel@honestempire.com>
// SPDX-License-Identifier: MIT

package cmd

import (
	"bytes"
	"errors"
	"io"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/unfunco/please/internal/config"
)

func runPlease(t *testing.T, tasks string, args ...string) (stdout, stderr string, err error) {
	t.Helper()
	t.Chdir(t.TempDir())
	if err := os.WriteFile("please.yaml", []byte(tasks), 0o600); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	cmd := FromArgs(args)
	cmd.SilenceErrors = true
	cmd.SetIn(strings.NewReader("input"))
	cmd.SetOut(&out)
	cmd.SetErr(&errOut)
	err = cmd.Execute()
	return out.String(), errOut.String(), err
}

func TestAllWithoutProgress(t *testing.T) {
	const tasks = `tasks:
  build:
    app:
      steps:
      - name: Compile
        exec: cat; echo output; echo diagnostic >&2; exit 1
`
	stdout, stderr, err := runPlease(t, tasks, "--no-progress", "build", "--all")
	if stdout != "output\n" || stderr != "diagnostic\n" || err == nil {
		t.Fatalf("stdout %q, stderr %q, error %v", stdout, stderr, err)
	}
}

func TestAllJobLimit(t *testing.T) {
	// The first two tasks must overlap. The third must wait until one of
	// them has finished, even though one task is in a nested group.
	const tasks = `tasks:
  build:
    one:
      steps:
      - exec: touch one; for _ in $(seq 100); do test -f two && exit; sleep 0.05; done; exit 1
      - exec: touch finished
    nested:
      two:
        steps:
        - exec: touch two; for _ in $(seq 100); do test -f one && exit; sleep 0.05; done; exit 1
        - exec: touch finished
    three:
      steps:
      - exec: test -f finished && echo third
`
	stdout, stderr, err := runPlease(t, tasks, "build", "--all", "--jobs", "2")
	if err != nil || stdout != "third\n" {
		t.Fatalf("stdout %q, stderr %q, error %v", stdout, stderr, err)
	}
}

func TestAllReportsEveryTask(t *testing.T) {
	const tasks = `tasks:
  build:
    steps:
    - exec: cat; echo own
    a:
      steps:
      - name: Compile
        exec: printf partial; exit 1
      - exec: echo skipped
    b:
      c:
        steps:
        - exec: echo first
        - exec: echo second
    build:
      steps:
      - name: Link
        exec: echo broken >&2; exit 2
  other:
    steps:
    - exec: echo other
`
	stdout, stderr, err := runPlease(t, tasks, "build", "--all", "--jobs", "1")
	if want := "own\npartialfirst\nsecond\n"; stdout != want {
		t.Errorf("stdout: got %q, want %q", stdout, want)
	}
	if want := "✓ build\n✗ a\n✓ b/c\n✗ build\nbroken\n"; stderr != want {
		t.Errorf("stderr: got %q, want %q", stderr, want)
	}
	const want = "please build a: Compile: exit status 1\nplease build build: Link: exit status 2"
	if err == nil || err.Error() != want {
		t.Errorf("error: got %v, want %q", err, want)
	}
}

func TestAllFinishesStderrBeforeNextStatus(t *testing.T) {
	const tasks = `tasks:
  build:
    a:
      steps:
      - exec: printf partial >&2
      - exec: echo complete
    b:
      steps:
      - exec: echo next
`
	stdout, stderr, err := runPlease(t, tasks, "build", "--all", "--jobs", "1")
	if err != nil || stdout != "complete\nnext\n" || stderr != "✓ a\npartial\n✓ b\n" {
		t.Fatalf("stdout %q, stderr %q, error %v", stdout, stderr, err)
	}
}

func TestAllReplaysLargeFailedTask(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	const tasks = `tasks:
  build:
    app:
      steps:
      - exec: head -c 2097152 /dev/zero
      - exec: echo failed >&2; exit 1
`
	stdout, stderr, err := runPlease(t, tasks, "build", "--all")
	if err == nil || stdout != strings.Repeat("\x00", 2<<20) || stderr != "✗ app\nfailed\n" {
		t.Fatalf("got %d bytes on stdout, stderr %q, error %v", len(stdout), stderr, err)
	}
	if files, err := os.ReadDir(tmp); err != nil || len(files) != 0 {
		t.Fatalf("temporary files: %v, error %v", files, err)
	}
}

type failingWriter struct {
	err error
}

func (w failingWriter) Write(p []byte) (int, error) {
	return len(p), w.err
}

func TestAllOutputErrors(t *testing.T) {
	writeErr := errors.New("write failed")
	for _, tt := range []struct {
		name           string
		stdout, stderr io.Writer
		want           string
		failTask       bool
	}{
		{"replay", failingWriter{writeErr}, io.Discard, "replay output", false},
		{"status", io.Discard, failingWriter{writeErr}, "report status", false},
		{"task and replay", failingWriter{writeErr}, io.Discard, "replay output", true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			steps := []*config.Step{{Exec: "echo output"}}
			if tt.failTask {
				steps = append(steps, &config.Step{Exec: "exit 2"})
			}
			cmd := New(config.Config{
				Path: "please.yaml",
				Tasks: map[string]config.Task{
					"build": {Tasks: map[string]config.Task{"app": {Steps: steps}}},
				},
			})
			cmd.SetArgs([]string{"build", "--all"})
			cmd.SilenceErrors = true
			cmd.SetOut(tt.stdout)
			cmd.SetErr(tt.stderr)
			err := cmd.Execute()
			if !errors.Is(err, writeErr) || !strings.Contains(err.Error(), "please build app: "+tt.want) {
				t.Fatalf("missing output error: %v", err)
			}
			var exit *exec.ExitError
			if tt.failTask && (!errors.As(err, &exit) || exit.ExitCode() != 2) {
				t.Fatalf("missing task failure: %v", err)
			}
		})
	}
}

func TestAllRejectsInvalidFlags(t *testing.T) {
	const tasks = `tasks:
  build:
    a:
      steps:
      - exec: echo ran
`
	for name, args := range map[string][]string{
		"no jobs":          {"build", "--all", "--jobs", "0"},
		"dry run no jobs":  {"build", "--dry-run", "--all", "--jobs", "0"},
		"jobs without all": {"build", "--jobs", "2"},
		"single task":      {"build", "a", "--all"},
	} {
		t.Run(name, func(t *testing.T) {
			if stdout, _, err := runPlease(t, tasks, args...); err == nil || stdout != "" {
				t.Errorf("expected an error before running, got %v and output %q", err, stdout)
			}
		})
	}
}
