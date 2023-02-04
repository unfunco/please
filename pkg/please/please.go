// Copyright © 2023 Daniel Morris <daniel@honestempire.com>
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at:
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// Package please.
package please

import (
	"io"

	"gopkg.in/yaml.v3"
)

// Config is a type...
type Config struct {
	Tasks map[string]*Task `yaml:"tasks"`
}

// Task is a type...
type Task struct {
	Steps []*Step `yaml:"steps"`
}

// Step is a type that represents a single executable unit of a Task.
type Step struct {
	Desc string `yaml:"desc"`
	Exec string `yaml:"exec"`
}

// ReadConfig reads from an io.Reader into a new Config.
func ReadConfig(in io.Reader) (*Config, error) {
	config := new(Config)
	err := yaml.NewDecoder(in).Decode(config)
	return config, err
}

// tasks returns.
func (c *Config) tasks() map[string]*Task {
	switch c.tasks.Kind {
	case yaml.MappingNode:
		var v string
		_ = c.tasks.Decode(&v)
	}

	return map[string]*Task{}
}

// String implements the fmt.Stringer interface.
func (s *Step) String() string {
	return s.Desc
}
