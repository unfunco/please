package cmd

import (
	"io"
	"os"

	"github.com/spf13/cobra"
)

// NewDefaultPleaseCommand ...
func NewDefaultPleaseCommand() *cobra.Command {
	return NewPleaseCommand(os.Stdin, os.Stdout, os.Stderr)
}

// NewPleaseCommand ...
func NewPleaseCommand(in io.Reader, out, err io.Writer) *cobra.Command {
	command := &cobra.Command{
		Use:  "please",
		Long: "Description of please.",
		RunE: func(cmd *cobra.Command, _ []string) error {
			return cmd.Help()
		},
	}

	command.SetIn(in)
	command.SetOut(out)
	command.SetErr(err)

	return command
}
