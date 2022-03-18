// Copyright © 2021 Daniel Morris
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at:
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package cmd

import (
	"io"
	"os"

	"github.com/spf13/cobra"
	versionCommand "github.com/unfunco/please/internal/cmd/version"
)

// NewDefaultPleaseCommand returns a please command configured with standard
// input, output, and error file descriptors.
func NewDefaultPleaseCommand() *cobra.Command {
	return NewPleaseCommand(os.Stdin, os.Stdout, os.Stderr)
}

// NewPleaseCommand returns a please command configured with the given input,
// output, and error file descriptors.
func NewPleaseCommand(in io.Reader, out, errOut io.Writer) *cobra.Command {
	command := &cobra.Command{
		Use:  "please <verb> <noun> [answers]",
		Long: "Long description of the please command.",
		RunE: func(cmd *cobra.Command, _ []string) error {
			return cmd.Help()
		},
	}

	command.SetIn(in)
	command.SetOut(out)
	command.SetErr(errOut)

	command.AddCommand(versionCommand.NewVersionCommand())

	return command
}
