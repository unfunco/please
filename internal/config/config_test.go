// SPDX-FileCopyrightText: 2026 Daniel Morris <daniel@honestempire.com>
// SPDX-License-Identifier: MIT

package config

import (
	"strings"
	"testing"
)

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
		{"flag", "tasks: {build: {--all: {}}}", `invalid task name "--all"`},
		{"reserved command", "tasks: {help: {}}", `reserved task name "help"`},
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
