// SPDX-FileCopyrightText: 2026 Daniel Morris <daniel@honestempire.com>
// SPDX-License-Identifier: MIT

package cmd

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"os"
	"sync"
)

const maxBufferedOutput = 1 << 20

// The first byte selects stdout (0) or stderr (1), followed by the byte count.
type recordHeader [9]byte

// A recorder holds one task's output until it can be printed together.
// Each write includes its destination and length so the index doesn't grow
// in memory when the recording spills to disk.
type recorder struct {
	mu            sync.Mutex
	buf           bytes.Buffer
	file          *os.File
	stderrMidLine bool
}

type recordedStream struct {
	rec    *recorder
	stderr bool
}

func (s recordedStream) Write(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	r := s.rec
	r.mu.Lock()
	defer r.mu.Unlock()

	var header recordHeader
	if s.stderr {
		header[0] = 1
	}
	binary.BigEndian.PutUint64(header[1:], uint64(len(p)))
	if r.file == nil && r.buf.Len()+len(header)+len(p) > maxBufferedOutput {
		if err := r.spill(); err != nil {
			return 0, err
		}
	}
	var dst io.Writer = &r.buf
	if r.file != nil {
		dst = r.file
	}
	if _, err := dst.Write(header[:]); err != nil {
		return 0, err
	}
	if s.stderr {
		r.stderrMidLine = p[len(p)-1] != '\n'
	}
	return dst.Write(p)
}

func (r *recorder) spill() error {
	f, err := os.CreateTemp("", "please-*")
	if err != nil {
		return err
	}
	// Unlink now so even an interrupted run leaves no output behind.
	if err := os.Remove(f.Name()); err != nil {
		_ = f.Close()
		return err
	}
	r.file = f
	_, err = r.buf.WriteTo(f)
	r.buf = bytes.Buffer{}
	return err
}

func (r *recorder) close() {
	if r.file != nil {
		_ = r.file.Close()
	}
}

func (r *recorder) replay(stdout, stderr io.Writer) error {
	var src io.Reader = &r.buf
	if r.file != nil {
		if _, err := r.file.Seek(0, io.SeekStart); err != nil {
			return err
		}
		src = bufio.NewReader(r.file)
	}
	var header recordHeader
	for {
		_, err := io.ReadFull(src, header[:])
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return err
		}
		dst := stdout
		if header[0] == 1 {
			dst = stderr
		}
		// CopyN discards a write error if the writer accepted the last byte.
		size := int64(binary.BigEndian.Uint64(header[1:]))
		n, err := io.Copy(dst, io.LimitReader(src, size))
		if err != nil {
			return err
		}
		if n != size {
			return io.ErrUnexpectedEOF
		}
	}
	if r.stderrMidLine {
		_, err := io.WriteString(stderr, "\n")
		return err
	}
	return nil
}
