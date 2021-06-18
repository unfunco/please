package please

import (
	"os/exec"
	"strings"
	"time"
)

// Step defines a small unit of work, many of which make up a Task.
type Step struct {
	Desc string        `yaml:"desc"`
	Exec string        `yaml:"exec"`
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
