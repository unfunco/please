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

package cmd

import (
	"runtime"

	"github.com/spf13/cobra"
	"github.com/unfunco/please/internal/version"
)

// NewVersionCommand returns a new version command that prints the
// semantic version of please, along with the runtime operating system and
// architecture.
func NewVersionCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print the please version number",
		Long:  "Displays the semantic version of please.",
		Args:  cobra.NoArgs,
		Run: func(cmd *cobra.Command, _ []string) {
			cmd.Printf("%v %v/%v\n", version.Version, runtime.GOOS, runtime.GOARCH)
		},
	}
}
