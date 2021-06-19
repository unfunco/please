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

import (
	"os/exec"
	"strings"
	"time"
)

// Step defines a small unit of work, many of which make up a Task.
type Step struct {
	Desc string `yaml:"desc"`
	Exec string `yaml:"exec"`

	// Wait sleeps for a time.Duration before Exec. Wait and Exec can be
	// contained in separate steps or combined in a single step,
	// Wait is always executed before Exec.
	Wait time.Duration `yaml:"wait"`
}

// Run runs a single Step as part of a Task.
func (s *Step) Run() error {
	time.Sleep(s.Wait)

	if s.Exec != "" {
		cmdParts := strings.Fields(s.Exec)
		cmd := exec.Command(cmdParts[0], cmdParts[1:]...)
		_, err := cmd.Output()
		if err != nil {
			return err
		}
	}

	return nil
}

// String implements the fmt.Stringer interface for a Step.
func (s *Step) String() string {
	return s.Desc
}
