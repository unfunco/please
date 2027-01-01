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
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/charmbracelet/x/term"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"github.com/unfunco/please/internal/config"
	"github.com/unfunco/please/internal/progress"
)

type taskOptions struct {
	dryRun     bool
	noProgress bool
}

func (o *taskOptions) bind(flags *pflag.FlagSet) {
	flags.BoolVar(&o.dryRun, "dry-run", false, "Show the task file and commands without running them")
	flags.BoolVar(&o.noProgress, "no-progress", false, "Disable spinners and task status lines")
}

// New builds the command tree for a validated configuration.
func New(cfg config.Config) *cobra.Command {
	please := &cobra.Command{
		Use:          "please",
		Short:        "Run tasks defined in please.yaml or please.yml",
		SilenceUsage: true,
	}
	var opts taskOptions
	opts.bind(please.PersistentFlags())
	addTasks(please, cfg.Path, cfg.Tasks, &opts)
	return please
}

func addTasks(parent *cobra.Command, file string, tasks map[string]config.Task, opts *taskOptions) {
	dir := filepath.Dir(file)
	for name, task := range tasks {
		var (
			all  bool
			jobs int
		)
		cmd := &cobra.Command{
			Use:  name,
			Args: cobra.NoArgs,
			RunE: func(cmd *cobra.Command, _ []string) error {
				if !all && cmd.Flags().Changed("jobs") {
					return errors.New("--jobs can only be used with --all")
				}
				if all && jobs < 1 {
					return errors.New("--jobs must be at least 1")
				}
				if !all && len(task.Steps) == 0 {
					return cmd.Help()
				}
				if opts.dryRun {
					selected := []groupTask{{steps: task.Steps}}
					if all {
						selected = collect(nil, task)
					}
					return preview(cmd, file, selected)
				}
				if all {
					return runAll(cmd, dir, task, jobs, opts.noProgress)
				}
				return runSteps(cmd.Context(), cmd.CommandPath(), dir, task.Steps, streams{
					in:         cmd.InOrStdin(),
					out:        cmd.OutOrStdout(),
					err:        cmd.ErrOrStderr(),
					noProgress: opts.noProgress,
				})
			},
		}
		if len(task.Tasks) > 0 {
			cmd.Short = "Subcommands: " + strings.Join(slices.Sorted(maps.Keys(task.Tasks)), ", ")
			cmd.Flags().BoolVar(&all, "all", false, "Run every task in this group in parallel")
			cmd.Flags().IntVar(&jobs, "jobs", runtime.GOMAXPROCS(0), "Maximum tasks to run at once with --all")
			addTasks(cmd, file, task.Tasks, opts)
		} else if len(task.Steps) == 1 {
			command, _, _ := strings.Cut(strings.TrimSpace(task.Steps[0].Exec), "\n")
			// Help capitalises the first word, which would corrupt a bare command.
			cmd.Short = cmp.Or(task.Steps[0].Name, "Run: "+command)
		}
		parent.AddCommand(cmd)
	}
}

func preview(cmd *cobra.Command, file string, tasks []groupTask) error {
	out := cmd.OutOrStdout()
	if _, err := fmt.Fprintf(out, "File: %q\n", file); err != nil {
		return err
	}
	for _, task := range tasks {
		if _, err := fmt.Fprintf(out, "\n%s\n", task.commandPath(cmd)); err != nil {
			return err
		}
		for _, step := range task.steps {
			if _, err := fmt.Fprintf(out, "  %q\n", step.Exec); err != nil {
				return err
			}
		}
	}
	return nil
}

// streams connects steps to their input and output. A nil in is empty.
type streams struct {
	in         io.Reader
	out, err   io.Writer
	noProgress bool
}

func runSteps(ctx context.Context, commandPath, dir string, steps []*config.Step, std streams) error {
	for i, step := range steps {
		if err := runStep(ctx, dir, step, std); err != nil {
			name := step.Name
			if name == "" {
				name = fmt.Sprintf("step %d", i+1)
			}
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
	if std.noProgress || step.Name == "" || !ok || !progress.Supported(proc.Stdout, proc.Stderr) {
		return runProcess(proc)
	}

	spinner := progress.Start(out, step.Name)
	proc.Stdout, proc.Stderr = spinner, spinner
	err := runProcess(proc)
	spinner.Stop(err == nil)
	return err
}
