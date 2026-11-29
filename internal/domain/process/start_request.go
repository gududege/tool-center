package process

// StartRequest is a request to start a process
type StartRequest struct {
	Target           string
	Runner           string
	RunnerPath       string
	RunnerOptions    []string
	Arguments        []string
	WorkingDirectory string
	Environment      []string
}
