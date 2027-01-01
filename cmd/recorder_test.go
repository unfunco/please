// SPDX-FileCopyrightText: 2026 Daniel Morris <daniel@honestempire.com>
// SPDX-License-Identifier: MIT

package cmd

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestRecorderSpills(t *testing.T) {
	var rec recorder
	t.Cleanup(rec.close)
	out := recordedStream{rec: &rec}
	errOut := recordedStream{rec: &rec, stderr: true}
	if _, err := io.WriteString(errOut, "before\n"); err != nil {
		t.Fatal(err)
	}
	if rec.file != nil {
		t.Fatal("short output should stay in memory")
	}

	data := bytes.Repeat([]byte{0, 1, '\n', 255}, maxBufferedOutput/4)
	if _, err := out.Write(data); err != nil {
		t.Fatal(err)
	}
	if rec.file == nil || rec.buf.Cap() != 0 {
		t.Fatal("expected the recording to move to disk")
	}
	if _, err := io.WriteString(errOut, "after"); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	if err := rec.replay(&stdout, &stderr); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(stdout.Bytes(), data) || stderr.String() != "before\nafter\n" {
		t.Fatalf("replayed %d bytes on stdout and %q on stderr", stdout.Len(), stderr.String())
	}
}

func TestRecorderSpillFailure(t *testing.T) {
	t.Setenv("TMPDIR", filepath.Join(t.TempDir(), "missing"))
	var rec recorder
	t.Cleanup(rec.close)
	out := recordedStream{rec: &rec}
	if _, err := out.Write(make([]byte, maxBufferedOutput+1)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected a missing temporary directory error, got %v", err)
	}
}
