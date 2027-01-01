// SPDX-FileCopyrightText: 2026 Daniel Morris <daniel@honestempire.com>
// SPDX-License-Identifier: MIT

package progress

import (
	"os"
	"path/filepath"
	"testing"
	"testing/synctest"
	"time"
)

func TestSpinner(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	const spinner = clearLine + "● Build"

	tests := map[string]struct {
		writes []string
		ok     bool
		want   string
	}{
		"success": {ok: true, want: spinner + clearLine + "✓ Build\n"},
		"failure": {want: spinner + clearLine + "✗ Build\n"},
		"output appears above the spinner": {
			writes: []string{"one\n"},
			ok:     true,
			want:   spinner + clearLine + "one\n" + spinner + clearLine + "✓ Build\n",
		},
		"unfinished line is not overwritten": {
			writes: []string{"Sure? ", "yes"},
			ok:     true,
			want:   spinner + clearLine + "Sure? yes\n✓ Build\n",
		},
		"invisible output does not add a line": {
			writes: []string{"\a"},
			ok:     true,
			want:   spinner + clearLine + "\a" + spinner + clearLine + "✓ Build\n",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			out, err := os.Create(filepath.Join(t.TempDir(), "out"))
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = out.Close() }()

			// Without the ticker, only writes redraw the spinner.
			s := &Spinner{out: out, name: "Build", quit: make(chan struct{})}
			s.draw()
			for _, w := range tt.writes {
				if _, err := s.Write([]byte(w)); err != nil {
					t.Fatal(err)
				}
			}
			s.Stop(tt.ok)

			got, err := os.ReadFile(out.Name())
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestSpinnerAnimates(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	out, err := os.Create(filepath.Join(t.TempDir(), "out"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = out.Close() }()

	synctest.Test(t, func(t *testing.T) {
		s := Start(out, "Build")
		synctest.Wait()
		time.Sleep(interval)
		synctest.Wait()
		s.Stop(true)
	})
	got, err := os.ReadFile(out.Name())
	if err != nil {
		t.Fatal(err)
	}
	const want = clearLine + "● Build" + clearLine + "◉ Build" + clearLine + "✓ Build\n"
	if string(got) != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
