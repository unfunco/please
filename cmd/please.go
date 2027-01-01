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
	"os"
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

// New builds the task commands for args, defaulting to the process arguments.
func New(args ...string) *cobra.Command {
	if args == nil {
		args = os.Args[1:]
	}
	please := &cobra.Command{
		Use:          "please",
		Short:        "Run tasks defined in please.yaml or please.yml",
		SilenceUsage: true,
	}
	noProgress := please.PersistentFlags().Bool("no-progress", false, "Disable spinners and task status lines")
	please.SetArgs(args)
	please.PersistentFlags().String("file", "", "Use this task file instead of searching parent directories")
	dryRun := please.PersistentFlags().Bool("dry-run", false, "Show the task file and commands without running them")

	// The file determines which commands exist. Parse global flags first so
	// we can distinguish task requests from help about please itself.
	flags := pflag.NewFlagSet(please.Name(), pflag.ContinueOnError)
	flags.BoolP("help", "h", false, "")
	flags.BoolP("version", "v", false, "")
	flags.AddFlagSet(please.PersistentFlags())
	flags.ParseErrorsAllowlist.UnknownFlagsHandling = pflag.PassUnknownFlagToArgs
	cfg, err := loadConfig(flags, args)
	if err != nil {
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

	addTasks(please, cfg.Path, cfg.Tasks, dryRun, noProgress)
	return please
}

func loadConfig(flags *pflag.FlagSet, args []string) (config.Config, error) {
	if err := flags.Parse(args); err != nil {
		return config.Config{}, err
	}
	if !flags.Changed("file") {
		return config.Load()
	}
	file, err := flags.GetString("file")
	if err != nil {
		return config.Config{}, err
	}
	if file == "" {
		return config.Config{}, errors.New("--file cannot be empty")
	}
	return config.LoadFile(file)
}

func addTasks(parent *cobra.Command, file string, tasks map[string]config.Task, dryRun, noProgress *bool) {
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
				if *dryRun {
					selected := []groupTask{{steps: task.Steps}}
					if all {
						selected = collect(nil, task)
					}
					return preview(cmd, file, selected)
				}
				if all {
					return runAll(cmd, dir, task, jobs, *noProgress)
				}
				return runSteps(cmd.Context(), cmd.CommandPath(), dir, task.Steps, streams{
					in:         cmd.InOrStdin(),
					out:        cmd.OutOrStdout(),
					err:        cmd.ErrOrStderr(),
					noProgress: *noProgress,
				})
			},
		}
		if len(task.Tasks) > 0 {
			cmd.Short = "Subcommands: " + strings.Join(slices.Sorted(maps.Keys(task.Tasks)), ", ")
			cmd.Flags().BoolVar(&all, "all", false, "Run every task in this group in parallel")
			cmd.Flags().IntVar(&jobs, "jobs", runtime.GOMAXPROCS(0), "Maximum tasks to run at once with --all")
			addTasks(cmd, file, task.Tasks, dryRun, noProgress)
		} else if len(task.Steps) == 1 {
			cmd.Short = task.Steps[0].Name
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
	if std.noProgress || step.Name == "" || !ok || !progress.Supported(proc.Stdout, proc.Stderr) {
		return runProcess(proc)
	}

	spinner := progress.Start(out, step.Name)
	proc.Stdout, proc.Stderr = spinner, spinner
	err := runProcess(proc)
	spinner.Stop(err == nil)
	return err
}
