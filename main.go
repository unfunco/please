// SPDX-FileCopyrightText: 2021 Daniel Morris <daniel@honestempire.com>
// SPDX-License-Identifier: MIT

package main

import (
	"context"
	"io"
	"os"
	"syscall"

	"charm.land/fang/v2"
	"github.com/unfunco/please/cmd"
	"github.com/unfunco/please/internal/version"
)

func main() {
	if err := fang.Execute(
		context.Background(),
		cmd.FromArgs(os.Args[1:]),
		fang.WithErrorHandler(func(w io.Writer, styles fang.Styles, err error) {
			// Capitalising an error can change the case of a file path.
			styles.ErrorText = styles.ErrorText.UnsetTransform()
			fang.DefaultErrorHandler(w, styles, err)
		}),
		fang.WithNotifySignal(os.Interrupt, syscall.SIGTERM),
		fang.WithVersion(version.Version),
	); err != nil {
		os.Exit(1)
	}
}
