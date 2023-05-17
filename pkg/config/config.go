// Copyright © 2023 Daniel Morris <daniel@honestempire.com>
//
//Licensed under the Apache License, Version 2.0 (the "License");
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

// Package config provides a parsing mechanism for the please configuration
// file.
package config

import (
	"errors"

	"gopkg.in/yaml.v3"
)

// Config defines the root configuration for please. A Config defines one or
// more tasks, where each task is a collection of steps executed by the
// please command.
type Config struct {
	Tasks map[string]Task `yaml:"tasks"`
}

// UnmarshalYAML implements the yaml.Unmarshaler interface for a Config.
func (c *Config) UnmarshalYAML(node *yaml.Node) error {
	if node.Kind != yaml.MappingNode {
		return errors.New("config must be a mapping node")
	}

	c.Tasks = make(map[string]Task)
	for i := 0; i < len(node.Content); i += 2 {
		k := node.Content[i]
		v := node.Content[i+1]
		noun := k.Value
		switch v.Kind {
		case yaml.MappingNode:
			tasks := make(map[string]Task)
			n := yaml.Node{
				Kind:    yaml.MappingNode,
				Content: v.Content,
			}
			if err := n.Decode(&tasks); err != nil {
				return err
			}
			for verb, b := range tasks {
				c.Tasks[verb+" "+noun] = b
			}
		case yaml.SequenceNode:
			var task Task
			if err := v.Decode(&task); err != nil {
				return err
			}
			c.Tasks[k.Value] = task
		default:
			return errors.New("task must be a mapping or sequence node")
		}
	}

	return nil
}

// A Task represents a collection of steps to be executed by the please command
// and is defined in the root configuration by a verb, or a combination of a
// verb and a noun.
type Task struct {
	Steps []Step `yaml:"steps"`
}

// A Step represents a single step in a task to be executed by the please
// command.
type Step struct {
	Desc string `yaml:"desc"`
	Exec string `yaml:"exec"`
}

// Parse parses the input into a Config.
func Parse(in []byte) (Config, error) {
	var config Config
	err := yaml.Unmarshal(in, &config)
	return config, err
}
