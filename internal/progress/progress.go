// SPDX-FileCopyrightText: 2026 Daniel Morris <daniel@honestempire.com>
// SPDX-License-Identifier: MIT

// Package progress shows the status of a running step in a terminal.
package progress

import (
	"bytes"
	"io"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/term"
)

const (
	interval  = 90 * time.Millisecond
	clearLine = "\r\x1b[K"

	cyan  = "36"
	green = "32"
	red   = "31"
)

var frames = []string{"●", "◉", "◎", "○", "◎", "◉"}

// Supported reports whether every stream can display a spinner.
func Supported(streams ...io.Writer) bool {
	if os.Getenv("TERM") == "dumb" {
		return false
	}
	for _, stream := range streams {
		f, ok := stream.(term.File)
		if !ok || !term.IsTerminal(f.Fd()) {
			return false
		}
	}
	return true
}

// Spinner animates beside a step's name until the step stops. Output written
// to it appears above the animation.
type Spinner struct {
	out  term.File
	name string
	quit chan struct{}
	done sync.WaitGroup

	mu    sync.Mutex
	frame int
	drawn bool
	// midLine is set while the step's output has an unfinished line, such as a
	// prompt, which drawing the spinner would overwrite.
	midLine bool
}

// Start draws a spinner beside name.
func Start(out term.File, name string) *Spinner {
	s := &Spinner{
		out:  out,
		name: strings.Join(strings.Fields(name), " "),
		quit: make(chan struct{}),
	}
	s.draw()
	s.done.Go(s.animate)
	return s
}

func (s *Spinner) animate() {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-s.quit:
			return
		case <-ticker.C:
			s.mu.Lock()
			s.frame = (s.frame + 1) % len(frames)
			s.draw()
			s.mu.Unlock()
		}
	}
}

func (s *Spinner) draw() {
	if s.midLine {
		return
	}
	name := s.name
	// A wrapped line cannot be cleared, so keep the spinner to a single row.
	if width, _, err := term.GetSize(s.out.Fd()); err == nil && width > 0 {
		name = ansi.Truncate(name, max(width-3, 0), "…")
	}
	_, _ = s.out.Write([]byte(clearLine + colour(cyan, frames[s.frame]) + " " + name))
	s.drawn = true
}

func (s *Spinner) clear() {
	if s.drawn {
		_, _ = s.out.Write([]byte(clearLine))
		s.drawn = false
	}
}

// Write prints a step's output above the spinner.
func (s *Spinner) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.clear()
	n, err := s.out.Write(p)

	tail := p
	if i := bytes.LastIndexByte(p, '\n'); i >= 0 {
		tail = p[i+1:]
		s.midLine = false
	}
	s.midLine = s.midLine || ansi.StringWidth(string(tail)) > 0
	s.draw()
	return n, err
}

// Stop replaces the spinner with a tick, or a cross if the step failed.
func (s *Spinner) Stop(ok bool) {
	close(s.quit)
	s.done.Wait()

	s.clear()
	line := mark(ok) + " " + s.name + "\n"
	if s.midLine {
		line = "\n" + line
	}
	_, _ = s.out.Write([]byte(line))
}

// Report prints a tick beside name, or a cross if it failed. The mark is only
// coloured in a terminal.
func Report(out io.Writer, name string, ok bool) error {
	m := mark(ok)
	if !Supported(out) {
		m = ansi.Strip(m)
	}
	_, err := io.WriteString(out, m+" "+name+"\n")
	return err
}

func mark(ok bool) string {
	if ok {
		return colour(green, "✓")
	}
	return colour(red, "✗")
}

func colour(code, text string) string {
	if os.Getenv("NO_COLOR") != "" {
		return text
	}
	return "\x1b[" + code + "m" + text + "\x1b[39m"
}
