// SPDX-FileCopyrightText: 2023 Daniel Morris <daniel@honestempire.com>
// SPDX-License-Identifier: MIT

package cmd

import (
	"bytes"
	"os"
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
	cmd := New()
	cmd.SetOut(&out)
	cmd.SetArgs([]string{"build", "app"})
	if err := cmd.Execute(); err == nil || !strings.Contains(err.Error(), "Compile") {
		t.Fatalf("expected Compile to fail, got %v", err)
	}
	if got := out.String(); got != "first" {
		t.Fatalf("expected only the first step's output, got %q", got)
	}
}
