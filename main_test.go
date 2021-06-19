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

package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/cucumber/godog"
	"github.com/cucumber/godog/colors"
	"github.com/cucumber/messages-go/v10"
	"github.com/unfunco/please/cmd"
)

var (
	scenarioExitCode int
	scenarioOutput   string
)

func TestMain(m *testing.M) {
	flag.Parse()

	format := "progress"
	for _, arg := range os.Args[1:] {
		if arg == "-test.v=true" {
			format = "pretty"
			break
		}
	}

	exitCode := godog.TestSuite{
		Name: "please",
		Options: &godog.Options{
			Format: format,
			Output: colors.Colored(os.Stdout),
			Paths:  flag.Args(),
		},
		ScenarioInitializer: InitialiseScenario,
	}.Run()

	if mExitCode := m.Run(); mExitCode > exitCode {
		exitCode = mExitCode
	}

	os.Exit(exitCode)
}

// InitialiseScenario is executed before each scenario.
// Every scenario should begin inside a clean directory.
func InitialiseScenario(ctx *godog.ScenarioContext) {
	ctx.Step(`^I have the config:$`, iHaveTheConfig)
	ctx.Step(`^I run please ([^"]*)`, iRunPlease)
	ctx.Step(`^I should see:$`, iShouldSee)
	ctx.Step(`^please should exit successfully$`, pleaseShouldExitSuccessfully)
}

func iHaveTheConfig(*messages.PickleStepArgument_PickleDocString) error {
	return godog.ErrPending
}

func iRunPlease(line string) error {
	please := cmd.NewPleaseCommand(os.Stdin, os.Stdout, os.Stderr)
	please.SetArgs(strings.Fields(line))
	return please.Execute()
}

func iShouldSee(output *messages.PickleStepArgument_PickleDocString) error {
	if scenarioOutput != output.String() {
		return errors.New("actual output does not match the expected output")
	}

	return nil
}

func pleaseShouldExitSuccessfully() error {
	if scenarioExitCode != 0 {
		return fmt.Errorf("exit code %d was unexpected", scenarioExitCode)
	}

	return nil
}
