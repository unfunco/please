// SPDX-FileCopyrightText: 2021 Daniel Morris <daniel@honestempire.com>
// SPDX-License-Identifier: MIT

package cmd

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"os/exec"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/charmbracelet/x/term"
	"github.com/spf13/cobra"
	"github.com/unfunco/please/internal/config"
	"github.com/unfunco/please/internal/progress"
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
		// Task names and flags aren't registered when the configuration fails.
		// Report the cause rather than an unknown command or flag.
		please.Args = cobra.ArbitraryArgs
		please.SetFlagErrorFunc(func(*cobra.Command, error) error { return err })
		please.RunE = func(*cobra.Command, []string) error { return err }
		return please
	}

	addTasks(please, cfg.Dir, cfg.Tasks)
	return please
}

func addTasks(parent *cobra.Command, dir string, tasks map[string]config.Task) {
	for name, task := range tasks {
		var (
			all  bool
			jobs int
		)
		cmd := &cobra.Command{
			Use:  name,
			Args: cobra.NoArgs,
			RunE: func(cmd *cobra.Command, _ []string) error {
				if all {
					return runAll(cmd, dir, task, jobs)
				}
				if cmd.Flags().Changed("jobs") {
					return errors.New("--jobs can only be used with --all")
				}
				if len(task.Steps) == 0 {
					return cmd.Help()
				}
				return runSteps(cmd.Context(), cmd.CommandPath(), dir, task.Steps, streams{
					in:  cmd.InOrStdin(),
					out: cmd.OutOrStdout(),
					err: cmd.ErrOrStderr(),
				})
			},
		}
		if len(task.Tasks) > 0 {
			cmd.Short = "Subcommands: " + strings.Join(slices.Sorted(maps.Keys(task.Tasks)), ", ")
			cmd.Flags().BoolVar(&all, "all", false, "Run every task in this group in parallel")
			cmd.Flags().IntVar(&jobs, "jobs", runtime.GOMAXPROCS(0), "Maximum tasks to run at once with --all")
			addTasks(cmd, dir, task.Tasks)
		} else if len(task.Steps) == 1 {
			cmd.Short = task.Steps[0].Name
		}
		parent.AddCommand(cmd)
	}
}

// streams connects steps to their input and output. A nil in is empty.
type streams struct {
	in       io.Reader
	out, err io.Writer
}

func runSteps(ctx context.Context, commandPath, dir string, steps []*config.Step, std streams) error {
	for i, step := range steps {
		name := cmp.Or(step.Name, fmt.Sprintf("step %d", i+1))
		if err := runStep(ctx, dir, step, std); err != nil {
			return fmt.Errorf("%s: %s: %w", commandPath, name, err)
		}
	}
	return nil
}

// runStep shows progress for named steps in a terminal. Other steps run with
// direct access to the streams.
func runStep(ctx context.Context, dir string, step *config.Step, std streams) error {
	proc := exec.CommandContext(ctx, "sh", "-c", step.Exec)
	proc.WaitDelay = 2 * time.Second
	proc.Dir = dir
	proc.Env = proc.Environ()
	for name, value := range step.Env {
		proc.Env = append(proc.Env, name+"="+value)
	}
	proc.Stdin, proc.Stdout, proc.Stderr = std.in, std.out, std.err

	out, ok := proc.Stderr.(term.File)
	if step.Name == "" || !ok || !progress.Supported(proc.Stdout, proc.Stderr) {
		return runProcess(proc)
	}

	spinner := progress.Start(out, step.Name)
	proc.Stdout, proc.Stderr = spinner, spinner
	err := runProcess(proc)
	spinner.Stop(err == nil)
	return err
}
