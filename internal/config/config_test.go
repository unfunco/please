// SPDX-FileCopyrightText: 2023 Daniel Morris <daniel@honestempire.com>
// SPDX-License-Identifier: MIT

package config

import (
	"bytes"
	"testing"

	"github.com/MakeNowJust/heredoc/v2"
)

var validConfig = heredoc.Doc(`
tasks:
  say:
    hello:
      steps:
      - exec: echo "Hello, world!"

  beep:
    steps:
    - exec: echo -ne '\007'
`)

func TestReadConfigValid(t *testing.T) {
	var buf bytes.Buffer
	buf.WriteString(validConfig)
	_, err := Parse(buf.Bytes())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestReadConfigInvalid(t *testing.T) {
	var buf bytes.Buffer
	buf.WriteString("invalid config")
	_, err := Parse(buf.Bytes())
	if err == nil {
		t.Fatalf("expected error, got nil")
	}
}
