// SPDX-FileCopyrightText: 2026 Daniel Morris <daniel@honestempire.com>
// SPDX-License-Identifier: MIT

//go:build !unix

package cmd

import "os/exec"

func runProcess(proc *exec.Cmd) error {
	return proc.Run()
}
