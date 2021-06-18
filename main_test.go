package main

import (
	"flag"
	"os"
	"testing"

	"github.com/cucumber/godog"
	"github.com/cucumber/messages-go/v10"
)

var options = godog.Options{
	Format: "progress",
}

func TestMain(m *testing.M) {
	flag.Parse()
	options.Paths = flag.Args()

	exitStatus := godog.TestSuite{
		Name:                "please",
		Options:             &options,
		ScenarioInitializer: InitialiseScenario,
	}.Run()

	if status := m.Run(); status > exitStatus {
		exitStatus = status
	}

	os.Exit(exitStatus)
}

func InitialiseScenario(ctx *godog.ScenarioContext) {
	ctx.Step(`^I have the config:$`, iHaveTheConfig)
	ctx.Step(`^I run please ([^"]*)`, iRunPlease)
	ctx.Step(`^I should see:$`, iShouldSee)
	ctx.Step(`^please should exit successfully$`, pleaseShouldExitSuccessfully)
}

func iHaveTheConfig(*messages.PickleStepArgument_PickleDocString) error {
	return godog.ErrPending
}

func iRunPlease(string) error {
	return godog.ErrPending
}

func iShouldSee(*messages.PickleStepArgument_PickleDocString) error {
	return godog.ErrPending
}

func pleaseShouldExitSuccessfully() error {
	return godog.ErrPending
}
