// SPDX-FileCopyrightText: 2021 Daniel Morris <daniel@honestempire.com>
// SPDX-License-Identifier: MIT

package cmd

import (
	"fmt"
	"io"
	"os"
	"runtime"

	"github.com/MakeNowJust/heredoc/v2"
	"github.com/spf13/cobra"
	"github.com/unfunco/please/internal/config"
	"github.com/unfunco/please/internal/version"
)

// NewDefaultPleaseCommand returns a please command configured with the standard
// input, output, and error file descriptors.
func NewDefaultPleaseCommand() *cobra.Command {
	return NewPleaseCommand(os.Stdin, os.Stdout, os.Stderr)
}

// NewPleaseCommand returns a please command configured with the given input,
// output, and error file descriptors.
func NewPleaseCommand(in io.Reader, out, errOut io.Writer) *cobra.Command {
	command := &cobra.Command{
		Use:     "please [verb] [noun]",
		Short:   "Short description of the please command.",
		Long:    heredoc.Doc("Long description of the please command."),
		Args:    cobra.RangeArgs(0, 2),
		Version: fmt.Sprintf("%v %s/%s", version.Version, runtime.GOOS, runtime.GOARCH),
		RunE: func(cmd *cobra.Command, _ []string) error {
			bytes, err := os.ReadFile("please.yaml")
			if err != nil {
				return err
			}
			x, err := config.Parse(bytes)
			if err != nil {
				return err
			}
			fmt.Println(x)
			return cmd.Help()
		},
	}

	command.SetIn(in)
	command.SetOut(out)
	command.SetErr(errOut)

	command.SetVersionTemplate(`{{ printf "%s\n" .Version }}`)
	command.CompletionOptions.DisableDefaultCmd = true

	return command
}
