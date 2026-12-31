// SPDX-FileCopyrightText: 2023 Daniel Morris <daniel@honestempire.com>
// SPDX-License-Identifier: MIT

// Package config loads tasks from a repository's please file.
package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Dir   string          `yaml:"-"`
	Tasks map[string]Task `yaml:"tasks"`
}

type Task struct {
	Steps []Step          `yaml:"steps"`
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
			path := filepath.Join(dir, name)
			data, err := os.ReadFile(path)
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			if err != nil {
				return Config{}, err
			}
			cfg := Config{Dir: dir}
			if err := yaml.Unmarshal(data, &cfg); err != nil {
				return Config{}, fmt.Errorf("%s: %w", path, err)
			}
			if len(cfg.Tasks) == 0 {
				return Config{}, fmt.Errorf("%s: no tasks defined", path)
			}
			return cfg, nil
		}
		if _, err := os.Stat(filepath.Join(dir, ".git")); !errors.Is(err, os.ErrNotExist) || dir == filepath.Dir(dir) {
			return Config{}, errors.New("no please.yaml or please.yml found")
		}
	}
}
