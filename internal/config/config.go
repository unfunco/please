// SPDX-FileCopyrightText: 2023 Daniel Morris <daniel@honestempire.com>
// SPDX-License-Identifier: MIT

// Package config loads tasks from a repository's please file.
package config

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"go.yaml.in/yaml/v3"
)

type Config struct {
	Path  string          `yaml:"-"`
	Tasks map[string]Task `yaml:"tasks"`
}

// Task has steps, subtasks or both. Loading a file replaces Exec and Matrix with
// the steps and subtasks they describe.
type Task struct {
	Exec   *string `yaml:"exec"`
	Matrix *Matrix `yaml:"matrix"`
	// Pointers preserve empty YAML list items so validation can reject them.
	Steps []*Step         `yaml:"steps"`
	Tasks map[string]Task `yaml:",inline"`
}

type Step struct {
	Name string            `yaml:"name"`
	Env  map[string]string `yaml:"env"`
	Exec string            `yaml:"exec"`
}

// Load searches from the working directory up to the repository root.
func Load() (Config, error) {
	dir, err := os.Getwd()
	if err != nil {
		return Config{}, err
	}
	for ; ; dir = filepath.Dir(dir) {
		for _, name := range []string{"please.yaml", "please.yml"} {
			cfg, err := LoadFile(filepath.Join(dir, name))
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			return cfg, err
		}
		_, err := os.Stat(filepath.Join(dir, ".git"))
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return Config{}, err
		}
		if err == nil || dir == filepath.Dir(dir) {
			return Config{}, errors.New("no please.yaml or please.yml found")
		}
	}
}

// LoadFile loads exactly the requested file without searching its parents.
func LoadFile(path string) (Config, error) {
	path, err := filepath.Abs(path)
	if err != nil {
		return Config{}, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, err
	}
	cfg, err := decode(data)
	if err != nil {
		return Config{}, fmt.Errorf("%s: %w", path, err)
	}
	cfg.Path = path
	return cfg, nil
}

func decode(data []byte) (Config, error) {
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	var cfg Config
	if err := dec.Decode(&cfg); err != nil && !errors.Is(err, io.EOF) {
		return Config{}, err
	}
	if len(cfg.Tasks) == 0 {
		return Config{}, errors.New("no tasks defined")
	}
	if err := dec.Decode(new(yaml.Node)); err == nil {
		return Config{}, errors.New("expected a single YAML document")
	} else if !errors.Is(err, io.EOF) {
		return Config{}, err
	}
	if err := resolveTasks("", cfg.Tasks); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

var envName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

func invalidTaskRune(r rune) bool {
	// Format controls can hide characters or change their display order.
	return unicode.IsSpace(r) || unicode.IsControl(r) || unicode.Is(unicode.Cf, r)
}

func invalidTaskName(name string) bool {
	return name == "" || strings.HasPrefix(name, "-") || strings.ContainsFunc(name, invalidTaskRune)
}

// resolveTasks validates tasks and expands their shorthand in place.
func resolveTasks(parent string, tasks map[string]Task) error {
	for _, name := range slices.Sorted(maps.Keys(tasks)) {
		if invalidTaskName(name) {
			return fmt.Errorf("%sinvalid task name %q", parent, name)
		}
		if parent == "" {
			switch name {
			case "help", "man", "completion", "__complete", "__completeNoDesc":
				return fmt.Errorf("reserved task name %q", name)
			}
		}
		path := parent + name
		task := tasks[name]
		if task.Exec != nil {
			if len(task.Steps) > 0 {
				return fmt.Errorf("%s: exec can't be combined with steps", path)
			}
			step := &Step{Exec: *task.Exec}
			if err := step.validate(); err != nil {
				return fmt.Errorf("%s: %w", path, err)
			}
			task.Exec, task.Steps = nil, []*Step{step}
		}
		if len(task.Steps) == 0 && len(task.Tasks) == 0 {
			return fmt.Errorf("%s: no steps or subtasks defined", path)
		}
		for i, step := range task.Steps {
			if err := step.validate(); err != nil {
				return fmt.Errorf("%s: step %d: %w", path, i+1, err)
			}
		}
		if task.Matrix != nil {
			if len(task.Tasks) > 0 {
				return fmt.Errorf("%s: matrix can't be combined with subtasks", path)
			}
			expanded, err := task.Matrix.expand(task.Steps)
			if err != nil {
				return fmt.Errorf("%s: matrix: %w", path, err)
			}
			task = Task{Tasks: expanded}
		}
		tasks[name] = task
		if err := resolveTasks(path+" ", task.Tasks); err != nil {
			return err
		}
	}
	return nil
}

func (s *Step) validate() error {
	if s == nil || strings.TrimSpace(s.Exec) == "" {
		return errors.New("missing exec")
	}
	if strings.ContainsRune(s.Exec, 0) {
		return errors.New("exec contains a null byte")
	}
	for _, key := range slices.Sorted(maps.Keys(s.Env)) {
		if !envName.MatchString(key) {
			return fmt.Errorf("invalid environment variable name %q", key)
		}
		if strings.ContainsRune(s.Env[key], 0) {
			return fmt.Errorf("%s contains a null byte", key)
		}
	}
	return nil
}
