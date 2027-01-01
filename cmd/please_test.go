// SPDX-FileCopyrightText: 2023 Daniel Morris <daniel@honestempire.com>
// SPDX-License-Identifier: MIT

package cmd

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNestedTask(t *testing.T) {
	t.Chdir(t.TempDir())
	const tasks = `tasks:
  build:
    app:
      steps:
      - exec: test -f please.yml && printf first
      - name: Compile
        exec: exit 1
      - exec: printf last
`
	if err := os.WriteFile("please.yml", []byte(tasks), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir("src", 0o700); err != nil {
		t.Fatal(err)
	}
	t.Chdir("src")

	var out bytes.Buffer
	cmd := FromArgs([]string{"build", "app"})
	cmd.SetOut(&out)
	if err := cmd.Execute(); err == nil || !strings.Contains(err.Error(), "Compile") {
		t.Fatalf("expected Compile to fail, got %v", err)
	}
	if got := out.String(); got != "first" {
		t.Fatalf("expected only the first step's output, got %q", got)
	}
}

func TestInvalidConfigRunsNothing(t *testing.T) {
	const tasks = `tasks:
  build:
    app:
      steps:
      - exec: echo started
      - name: Compile
    other:
      steps:
      - exec: echo other
`
	for _, args := range [][]string{{"build", "app"}, {"build", "other"}, {"build", "--all"}} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			stdout, _, err := runPlease(t, tasks, args...)
			if err == nil || !strings.Contains(err.Error(), "please.yaml: build app: step 2: missing exec") {
				t.Fatalf("expected a configuration error, got %v", err)
			}
			if stdout != "" {
				t.Fatalf("unexpected task output %q", stdout)
			}
		})
	}
}

func TestHelpWithMalformedConfig(t *testing.T) {
	for _, args := range [][]string{
		{"build", "--help"}, {"help", "build"}, {"--file", "please.yaml", "build", "-h"},
	} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			out, _, err := runPlease(t, "tasks: [", args...)
			if err == nil || !strings.Contains(err.Error(), "please.yaml: yaml:") || out != "" {
				t.Fatalf("expected the YAML error instead of root help, got %v, stdout %q", err, out)
			}
		})
	}
	t.Run("root help", func(t *testing.T) {
		out, _, err := runPlease(t, "tasks: [", "--help")
		if err != nil || !strings.Contains(out, "Run tasks") {
			t.Fatalf("expected root help, got %v, stdout %q", err, out)
		}
	})
}

func TestExplicitFile(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.WriteFile("please.yaml", []byte("tasks: ["), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir("config", 0o700); err != nil {
		t.Fatal(err)
	}
	const tasks = `tasks:
  build:
    app:
      steps:
      - exec: test -f custom.yml && printf selected
`
	path := filepath.Join("config", "custom.yml")
	if err := os.WriteFile(path, []byte(tasks), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{
		{"--file", path, "build", "app"},
		{"build", "app", "--file=" + path},
		{"build", "--all", "--file", path},
	} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			var out, stderr bytes.Buffer
			cmd := FromArgs(args)
			cmd.SetOut(&out)
			cmd.SetErr(&stderr)
			if err := cmd.Execute(); err != nil || out.String() != "selected" {
				t.Fatalf("stdout %q, stderr %q, error %v", out.String(), stderr.String(), err)
			}
		})
	}
}

func TestExplicitFileNeverFallsBack(t *testing.T) {
	const tasks = `tasks: {build: {steps: [{exec: echo unexpected}]}}`
	for _, file := range []string{"missing.yml", "", "invalid.yml"} {
		t.Run("file="+file, func(t *testing.T) {
			t.Chdir(t.TempDir())
			if err := os.WriteFile("invalid.yml", []byte("tasks: ["), 0o600); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile("please.yaml", []byte(tasks), 0o600); err != nil {
				t.Fatal(err)
			}
			var out bytes.Buffer
			cmd := FromArgs([]string{"build", "--file=" + file})
			cmd.SetOut(&out)
			cmd.SilenceErrors = true
			if err := cmd.Execute(); err == nil || out.Len() != 0 {
				t.Fatalf("stdout %q, error %v", out.String(), err)
			}
		})
	}
}

func TestDryRun(t *testing.T) {
	const tasks = `tasks:
  build:
    steps:
    - exec: touch ran
    z:
      steps:
      - exec: echo "$VALUE"
        env: {VALUE: private}
    a:
      steps:
      - exec: touch ran
      - exec: echo done
`
	const own = "\nplease build\n  \"touch ran\"\n"
	const children = "\nplease build a\n  \"touch ran\"\n  \"echo done\"\n" +
		"\nplease build z\n  \"echo \\\"$VALUE\\\"\"\n"
	for _, tt := range []struct {
		args []string
		want string
	}{
		{[]string{"build", "--dry-run"}, own},
		{[]string{"--dry-run", "build", "--all", "--file", "please.yaml"}, own + children},
	} {
		t.Run(strings.Join(tt.args, " "), func(t *testing.T) {
			out, stderr, err := runPlease(t, tasks, tt.args...)
			path, pathErr := filepath.Abs("please.yaml")
			if pathErr != nil {
				t.Fatal(pathErr)
			}
			if want := fmt.Sprintf("File: %q\n", path) + tt.want; err != nil || out != want || stderr != "" {
				t.Fatalf("stdout %q, stderr %q, error %v", out, stderr, err)
			}
			if _, err := os.Stat("ran"); !os.IsNotExist(err) {
				t.Fatalf("expected no side effects, got %v", err)
			}
		})
	}
}

func TestStepEnv(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("INHERITED", "inherited")
	t.Setenv("OVERRIDDEN", "parent")
	const tasks = `tasks:
  show:
    steps:
    - env:
        OVERRIDDEN: step
      exec: &show printf '%s %s\n' "$INHERITED" "$OVERRIDDEN"
    - exec: *show
`
	if err := os.WriteFile("please.yaml", []byte(tasks), 0o600); err != nil {
		t.Fatal(err)
	}

	var out bytes.Buffer
	cmd := FromArgs([]string{"show"})
	cmd.SetOut(&out)
	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}
	if got, want := out.String(), "inherited step\ninherited parent\n"; got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}

func TestMatrix(t *testing.T) {
	// Z sorts after A, so the command path must follow the written order.
	const tasks = `tasks:
  build:
    matrix:
      Z: [one, two, three]
      A: [1.10, yes]
      exclude:
      - Z: one
        A: yes
      - Z: three
    steps:
    - exec: printf '%s ' "$Z"
    - exec: echo "$A"
    - exec: echo "$Z"
      env: {Z: step}
`
	for _, tt := range []struct {
		args []string
		want string
	}{
		{[]string{"build", "two", "yes"}, "two yes\nstep\n"},
		{[]string{"build", "two", "--all", "--jobs", "1"}, "two 1.10\nstep\ntwo yes\nstep\n"},
		{[]string{"build", "--all", "--jobs", "1"}, "one 1.10\nstep\ntwo 1.10\nstep\ntwo yes\nstep\n"},
	} {
		t.Run(strings.Join(tt.args, " "), func(t *testing.T) {
			stdout, stderr, err := runPlease(t, tasks, tt.args...)
			if err != nil || stdout != tt.want {
				t.Fatalf("stdout %q, stderr %q, error %v", stdout, stderr, err)
			}
		})
	}
}

func TestDirectExec(t *testing.T) {
	const tasks = `tasks:
  check:
    exec: echo own
    vet:
      exec: |
        echo vetted
        echo done
`
	stdout, stderr, err := runPlease(t, tasks, "check", "--all", "--jobs", "1")
	if err != nil || stdout != "own\nvetted\ndone\n" {
		t.Fatalf("stdout %q, stderr %q, error %v", stdout, stderr, err)
	}
	stdout, _, err = runPlease(t, tasks, "check", "--help")
	if err != nil || !strings.Contains(stdout, "Run: echo vetted") || strings.Contains(stdout, "echo done") {
		t.Fatalf("expected the command's first line in the help, got %v, stdout %q", err, stdout)
	}
}
