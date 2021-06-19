// Copyright © 2021 Daniel Morris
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

import "fmt"

// Task ...
type Task struct {
	Steps []Step `yaml:"steps"`
}

// Run sequentially runs each step within a Task.
func (t *Task) Run() error {
	for _, step := range t.Steps {
		err := step.Run()
		if err != nil {
			return err
		}
	}

	return nil
}

// String implements the fmt.Stringer interface for a Task.
func (t *Task) String() string {
	return fmt.Sprintf("Task with %d steps", len(t.Steps))
}
