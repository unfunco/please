package please

// Step ...
type Step struct {
	Desc string `yaml:"desc"`
	Exec string `yaml:"exec"`
}

// String implements the fmt.Stringer interface for a Step.
func (s *Step) String() string {
	return s.Desc
}
