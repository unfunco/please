// Copyright © 2022 Daniel Morris <daniel@honestempire.com>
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

package config

import "gopkg.in/yaml.v3"

// Task defines one or more steps to be executed.
type Task struct {
	Steps []Step `yaml:"steps"`
}

// UnmarshalYAML implements the yaml.Unmarshaler interface.
func (t *Task) UnmarshalYAML(value *yaml.Node) error {
	var steps []Step
	if err := value.Decode(&steps); err != nil {
		return err
	}
	t.Steps = steps
	return nil
}
