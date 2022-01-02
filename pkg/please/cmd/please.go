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
	"io/ioutil"
	"os"

	"github.com/spf13/cobra"
	"github.com/unfunco/please/pkg/please"
	"gopkg.in/yaml.v3"
)

const pleaseCommand = "please"

// NewDefaultPleaseCommand returns a please command configured with standard
// input, output, and error streams.
func NewDefaultPleaseCommand() *cobra.Command {
	return NewPleaseCommand(os.Stdin, os.Stdout, os.Stderr)
}

// NewPleaseCommand returns a please command configured with the given input,
// output, and error streams.
func NewPleaseCommand(in io.Reader, out, errOut io.Writer) *cobra.Command {
	command := &cobra.Command{
		Use:  pleaseCommand,
		Long: ``,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return cmd.Help()
		},
	}

	command.SetIn(in)
	command.SetOut(out)
	command.SetErr(errOut)

	// This needs to check the local directory, and then it should walk the
	// directory tree upwards, looking for additional config files to merge.
	// It should walk all the way to the home directory. If it can't find any
	// files then it shouldn't throw an error, it should instead just show the
	// default help page.
	file, err := ioutil.ReadFile("please.yaml")
	if err != nil {
		panic(err)
	}

	var config please.Config
	err = yaml.Unmarshal(file, &config)
	if err != nil {
		panic(err)
	}

	command.AddCommand(NewVersionCommand())

	return command
}
