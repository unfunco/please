// SPDX-FileCopyrightText: 2021 Daniel Morris <daniel@honestempire.com>
// SPDX-License-Identifier: MIT

package main

import (
	"fmt"
	"os"

	"github.com/unfunco/please/cmd"
)

type exitCode int

const (
	exitOK exitCode = iota
	exitError
)

func main() {
	code := int(mainRun())
	os.Exit(code)
}

func mainRun() exitCode {
	please := cmd.NewDefaultPleaseCommand()
	if err := please.Execute(); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err.Error())
		return exitError
	}
	return exitOK
}
