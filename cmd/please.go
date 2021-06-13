package cmd

import (
	"io"
	"os"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"github.com/unfunco/please/internal/please"
)

type Config struct {
	Tasks []please.Task `yaml:"tasks"`
}

// NewDefaultPleaseCommand returns a please command configured with standard
// input, output, and error streams.
func NewDefaultPleaseCommand() *cobra.Command {
	return NewPleaseCommand(os.Stdin, os.Stdout, os.Stderr)
}

// NewPleaseCommand returns a please command configured with the given input,
// output, and error streams.
func NewPleaseCommand(in io.Reader, out, err io.Writer) *cobra.Command {
	command := &cobra.Command{
		Use:  "please",
		Long: "Long description of please.",
		PersistentPreRunE: func(cmd *cobra.Command, _ []string) error {
			return initConfig(cmd)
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

func initConfig(_ *cobra.Command) error {
	v := viper.New()
	v.SetConfigName("please")
	v.SetConfigType("yaml")
	v.AddConfigPath(".")

	if err := v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return err
		}
	}

	return nil
}
