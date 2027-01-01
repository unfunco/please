// SPDX-FileCopyrightText: 2027 Daniel Morris <daniel@honestempire.com>
// SPDX-License-Identifier: MIT

package config

import (
	"errors"
	"fmt"
	"maps"
	"slices"

	"go.yaml.in/yaml/v3"
)

// Matrix repeats a task for each combination of its variables. Variables keep
// the order they're written in because it's also the order of the subcommands.
type Matrix struct {
	variables []variable
	exclude   []map[string]string
}

type variable struct {
	name   string
	values []string
}

func (m *Matrix) UnmarshalYAML(node *yaml.Node) error {
	// Reading the nodes directly skips the decoder's duplicate key check.
	if err := node.Decode(new(map[string]yaml.Node)); err != nil {
		return err
	}
	for i := 0; i < len(node.Content); i += 2 {
		key, value := node.Content[i], node.Content[i+1]
		switch key.Value {
		case "include":
			return fmt.Errorf("yaml: line %d: matrix include is not supported", key.Line)
		case "exclude":
			if err := value.Decode(&m.exclude); err != nil {
				return err
			}
		default:
			// The decoder drops null items unless they're pointers.
			var items []*string
			if err := value.Decode(&items); err != nil {
				return err
			}
			v := variable{name: key.Value}
			for _, item := range items {
				if item == nil {
					item = new(string)
				}
				v.values = append(v.values, *item)
			}
			m.variables = append(m.variables, v)
		}
	}
	return nil
}

func (m *Matrix) validate() error {
	if len(m.variables) == 0 {
		return errors.New("no variables defined")
	}
	allowed := make(map[string][]string, len(m.variables))
	for _, v := range m.variables {
		if !envName.MatchString(v.name) {
			return fmt.Errorf("invalid environment variable name %q", v.name)
		}
		if len(v.values) == 0 {
			return fmt.Errorf("%s has no values", v.name)
		}
		for i, value := range v.values {
			if invalidTaskName(value) {
				return fmt.Errorf("%s: %q can't be used as a task name", v.name, value)
			}
			if slices.Contains(v.values[:i], value) {
				return fmt.Errorf("%s: duplicate value %q", v.name, value)
			}
		}
		allowed[v.name] = v.values
	}
	for i, entry := range m.exclude {
		if len(entry) == 0 {
			return fmt.Errorf("exclude %d: no variables defined", i+1)
		}
		for _, name := range slices.Sorted(maps.Keys(entry)) {
			values, ok := allowed[name]
			if !ok {
				return fmt.Errorf("exclude %d: unknown variable %q", i+1, name)
			}
			if !slices.Contains(values, entry[name]) {
				return fmt.Errorf("exclude %d: %s has no value %q", i+1, name, entry[name])
			}
		}
	}
	return nil
}

// expand returns a tree of tasks with one level for each variable.
func (m *Matrix) expand(steps []*Step) (map[string]Task, error) {
	if err := m.validate(); err != nil {
		return nil, err
	}
	tasks := m.combine(m.variables, map[string]string{}, steps)
	if len(tasks) == 0 {
		return nil, errors.New("every combination is excluded")
	}
	return tasks, nil
}

func (m *Matrix) combine(variables []variable, env map[string]string, steps []*Step) map[string]Task {
	tasks := make(map[string]Task)
	current, rest := variables[0], variables[1:]
	for _, value := range current.values {
		env[current.name] = value
		if len(rest) > 0 {
			// A group is left empty when all of its combinations are excluded.
			if group := m.combine(rest, env, steps); len(group) > 0 {
				tasks[value] = Task{Tasks: group}
			}
		} else if !m.excludes(env) {
			tasks[value] = Task{Steps: withEnv(steps, env)}
		}
	}
	return tasks
}

// excludes reports whether env has every value in any of the exclusions.
func (m *Matrix) excludes(env map[string]string) bool {
	return slices.ContainsFunc(m.exclude, func(entry map[string]string) bool {
		for name, value := range entry {
			if env[name] != value {
				return false
			}
		}
		return true
	})
}

// withEnv copies steps and adds env to each. A step's own variables win.
func withEnv(steps []*Step, env map[string]string) []*Step {
	copies := make([]*Step, len(steps))
	for i, step := range steps {
		merged := maps.Clone(env)
		maps.Copy(merged, step.Env)
		copies[i] = &Step{Name: step.Name, Env: merged, Exec: step.Exec}
	}
	return copies
}
