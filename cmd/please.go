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
	"github.com/spf13/viper"
	"github.com/unfunco/please/internal/please"
)

// NewDefaultPleaseCommand returns a please command configured with standard
// input, output, and error streams.
func NewDefaultPleaseCommand() *cobra.Command {
	return NewPleaseCommand(os.Stdin, os.Stdout, os.Stderr)
}

// NewPleaseCommand returns a please command configured with the given input,
// output, and error streams.
func NewPleaseCommand(in io.Reader, out, err io.Writer) *cobra.Command {
	command := &cobra.Command{
		Use:   "please",
		Short: "Yet another YAML defined task runner.",
		Long:  "Long description of please.",
		PersistentPreRunE: func(cmd *cobra.Command, _ []string) error {
			var cfg please.Config
			return hydrateConfig(&cfg)
		},
		RunE: func(cmd *cobra.Command, _ []string) error {
			return cmd.Help()
		},
	}

	command.SetIn(in)
	command.SetOut(out)
	command.SetErr(err)

	return command
}

func hydrateConfig(cfg *please.Config) error {
	v := viper.New()
	v.SetConfigName("please")
	v.SetConfigType("yaml")
	v.AddConfigPath(".")

	if err := v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return err
		}
	}

	if err := v.Unmarshal(cfg); err != nil {
		return err
	}

	return nil
}
