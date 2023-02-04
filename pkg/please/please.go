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

package please

import (
	"os"

	"gopkg.in/yaml.v3"
)

// Config represents the root configuration for please. A Config defines one or
// more tasks, where each task is a collection of steps executed by the
// please command.
type Config struct {
	Tasks map[string]*Task `yaml:"tasks"`
}

// Task represents a collection of steps to be executed by the please command
// and is defined in the root configuration by a verb, or a combination of a
// verb and a noun.
type Task struct {
	Steps []*Step `yaml:"steps"`
}

// Step represents a single step in a task to be executed by the please command.
type Step struct {
	Exec string `yaml:"exec"`
}

// LoadConfig populates a Config struct from the contents of please.yaml
// in the current working directory.
func LoadConfig() (*Config, error) {
	f, err := os.Open("please.yaml")
	if err != nil {
		return nil, err
	}

	defer func(f *os.File) { _ = f.Close() }(f)

	decoder := yaml.NewDecoder(f)
	decoder.KnownFields(false)

	var config Config
	if err = decoder.Decode(&config); err != nil {
		return nil, err
	}

	return &config, nil
}
