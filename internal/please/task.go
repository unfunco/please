package please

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
