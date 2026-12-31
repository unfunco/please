// SPDX-FileCopyrightText: 2021 Daniel Morris <daniel@honestempire.com>
// SPDX-License-Identifier: MIT

package cmd

import (
	"cmp"
	"fmt"
	"maps"
	"os/exec"
	"slices"
	"strings"

	"github.com/spf13/cobra"
	"github.com/unfunco/please/internal/config"
)

// New builds the please command from the repository's tasks.
func New() *cobra.Command {
	please := &cobra.Command{
		Use:          "please",
		Short:        "Run tasks defined in please.yaml or please.yml",
		SilenceUsage: true,
	}

	cfg, err := config.Load()
	if err != nil {
		please.RunE = func(*cobra.Command, []string) error { return err }
		return please
	}

	addTasks(please, cfg.Dir, cfg.Tasks)
	return please
}

func addTasks(parent *cobra.Command, dir string, tasks map[string]config.Task) {
	for name, task := range tasks {
		cmd := &cobra.Command{
			Use:  name,
			Args: cobra.NoArgs,
			RunE: func(cmd *cobra.Command, _ []string) error {
				if len(task.Steps) == 0 {
					return cmd.Help()
				}
				return runSteps(cmd, dir, task.Steps)
			},
		}
		if len(task.Tasks) > 0 {
			cmd.Short = "Subcommands: " + strings.Join(slices.Sorted(maps.Keys(task.Tasks)), ", ")
			addTasks(cmd, dir, task.Tasks)
		} else if len(task.Steps) == 1 {
			cmd.Short = task.Steps[0].Name
		}
		parent.AddCommand(cmd)
	}
}

func runSteps(cmd *cobra.Command, dir string, steps []config.Step) error {
	for i, step := range steps {
		name := cmp.Or(step.Name, fmt.Sprintf("step %d", i+1))
		if strings.TrimSpace(step.Exec) == "" {
			return fmt.Errorf("%s: %s: missing exec", cmd.CommandPath(), name)
		}
		proc := exec.CommandContext(cmd.Context(), "sh", "-c", step.Exec)
		proc.Dir = dir
		proc.Stdin, proc.Stdout, proc.Stderr = cmd.InOrStdin(), cmd.OutOrStdout(), cmd.ErrOrStderr()
		if err := proc.Run(); err != nil {
			return fmt.Errorf("%s: %s: %w", cmd.CommandPath(), name, err)
		}
	}
	return nil
}
