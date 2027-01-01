// SPDX-FileCopyrightText: 2026 Daniel Morris <daniel@honestempire.com>
// SPDX-License-Identifier: MIT

package cmd

import (
	"errors"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"github.com/unfunco/please/internal/config"
)

// FromArgs loads the selected task file and prepares the CLI for args.
func FromArgs(args []string) *cobra.Command {
	flags := pflag.NewFlagSet("please", pflag.ContinueOnError)
	cfg, err := loadConfig(flags, args)
	please := New(cfg)
	please.SetArgs(args)
	please.PersistentFlags().AddFlag(flags.Lookup("file"))
	if err == nil {
		return please
	}

	// Without task commands Cobra would show root help for task --help
	// or help task. Dispatch both to the original configuration error.
	if flags.Arg(0) == "help" && flags.NArg() > 1 {
		please.SetArgs([]string{})
	}
	please.DisableFlagParsing = flags.NArg() > 0
	please.Args = cobra.ArbitraryArgs
	please.SetFlagErrorFunc(func(*cobra.Command, error) error { return err })
	please.RunE = func(*cobra.Command, []string) error { return err }
	return please
}

func loadConfig(flags *pflag.FlagSet, args []string) (config.Config, error) {
	// Parse global flags before Cobra resolves the file's task commands.
	var opts taskOptions
	opts.bind(flags)
	flags.BoolP("help", "h", false, "")
	flags.BoolP("version", "v", false, "")
	file := flags.String("file", "", "Use this task file instead of searching parent directories")
	flags.ParseErrorsAllowlist.UnknownFlagsHandling = pflag.PassUnknownFlagToArgs
	if err := flags.Parse(args); err != nil {
		return config.Config{}, err
	}
	if !flags.Changed("file") {
		return config.Load()
	}
	if *file == "" {
		return config.Config{}, errors.New("--file cannot be empty")
	}
	return config.LoadFile(*file)
}
