// SPDX-FileCopyrightText: 2021 Daniel Morris <daniel@honestempire.com>
// SPDX-License-Identifier: MIT

package cmd

import (
	"cmp"
	"fmt"
	"maps"
	"os/exec"
	"runtime"
	"slices"
	"strings"

	"github.com/spf13/cobra"
	"github.com/unfunco/please/internal/config"
	"github.com/unfunco/please/internal/version"
)

// New builds the please command from the repository's tasks.
func New() *cobra.Command {
	root := &cobra.Command{
		Use:          "please",
		Short:        "Run tasks defined in please.yaml or please.yml",
		Version:      fmt.Sprintf("%s %s/%s", version.Version, runtime.GOOS, runtime.GOARCH),
		SilenceUsage: true,
	}
	root.SetVersionTemplate(`{{ printf "%s\n" .Version }}`)
	root.CompletionOptions.DisableDefaultCmd = true

	cfg, err := config.Load()
	if err != nil {
		root.RunE = func(*cobra.Command, []string) error { return err }
		return root
	}
	addTasks(root, cfg.Dir, cfg.Tasks)
	return root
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
