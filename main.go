// SPDX-FileCopyrightText: 2021 Daniel Morris <daniel@honestempire.com>
// SPDX-License-Identifier: MIT

package main

import (
	"context"
	"os"

	"charm.land/fang/v2"
	"github.com/unfunco/please/cmd"
	"github.com/unfunco/please/internal/version"
)

func main() {
	if err := fang.Execute(
		context.Background(),
		cmd.New(),
		fang.WithVersion(version.Version),
	); err != nil {
		os.Exit(1)
	}
}
