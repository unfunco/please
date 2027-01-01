// SPDX-FileCopyrightText: 2026 Daniel Morris <daniel@honestempire.com>
// SPDX-License-Identifier: MIT

package config

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

func TestLoadRepositoryMarkerError(t *testing.T) {
	t.Chdir(t.TempDir())
	// A symlink loop fails consistently even when running as root.
	if err := os.Symlink(".git", ".git"); err != nil {
		t.Fatal(err)
	}
	_, err := Load()
	var pathErr *os.PathError
	if !errors.Is(err, syscall.ELOOP) || !errors.As(err, &pathErr) || filepath.Base(pathErr.Path) != ".git" {
		t.Fatalf("expected the .git lookup error, got %v", err)
	}
}

func TestLoadStopsAtWorktree(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.WriteFile("please.yaml", []byte("tasks: {a: {steps: [{exec: echo}]}}"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir("worktree", 0o700); err != nil {
		t.Fatal(err)
	}
	t.Chdir("worktree")
	if err := os.WriteFile(".git", []byte("gitdir: ../git"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "no please.yaml or please.yml found") {
		t.Fatalf("expected discovery to stop at the worktree, got %v", err)
	}
}

func TestInvalidConfig(t *testing.T) {
	tests := []struct {
		name, data, want string
	}{
		{"empty file", "", "no tasks defined"},
		{"unknown field", "tasks: {}\ntaks: {}", "field taks not found"},
		{"extra document", "tasks: {a: {steps: [{exec: echo}]}}\n---\ntasks: {}", "single YAML document"},
		{"empty task", "tasks: {build: {app: {}}}", "build app: no steps or subtasks"},
		{"blank name", "tasks: {'': {}}", `invalid task name ""`},
		{"multiple words", "tasks: {two words: {}}", `invalid task name "two words"`},
		{"non-breaking space", `tasks: {"two\u00a0words": {}}`, `invalid task name "two\u00a0words"`},
		{"control character", `tasks: {"build\x1b": {}}`, `invalid task name "build\x1b"`},
		{"zero-width space", `tasks: {"bu\u200bild": {steps: [{exec: echo}]}}`, `invalid task name "bu\u200bild"`},
		{"text direction override", `tasks: {build: {"a\u202eb": {steps: [{exec: echo}]}}}`, `invalid task name "a\u202eb"`},
		{"flag", "tasks: {build: {--all: {}}}", `invalid task name "--all"`},
		{"reserved command", "tasks: {help: {}}", `reserved task name "help"`},
		{"hidden command", "tasks: {__completeNoDesc: {}}", `reserved task name "__completeNoDesc"`},
		{"unknown step field", "tasks: {build: {app: {steps: [{exec: echo, envs: {}}]}}}", "field envs not found"},
		{"blank command", "tasks: {build: {steps: [{exec: '  '}]}}", "build: step 1: missing exec"},
		{"empty list item", "tasks: {a: {steps: [{exec: echo}, null]}}", "a: step 2: missing exec"},
		{"null byte in command", `tasks: {a: {steps: [{exec: "echo\0"}]}}`, "exec contains a null byte"},
		{"invalid variable", "tasks: {a: {steps: [{exec: echo, env: {1BAD: x}}]}}", `invalid environment variable name "1BAD"`},
		{"null byte in value", `tasks: {a: {steps: [{exec: echo, env: {KEY: "x\0"}}]}}`, "KEY contains a null byte"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := decode([]byte(tt.data)); err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("expected an error containing %q, got %v", tt.want, err)
			}
		})
	}
}

func TestValidTaskNames(t *testing.T) {
	const data = `tasks:
  "pr\u00e9parer":
    help:
      steps:
      - exec: echo
`
	if _, err := decode([]byte(data)); err != nil {
		t.Fatal(err)
	}
}
