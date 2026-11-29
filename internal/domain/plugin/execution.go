package plugin

// ExecutionDefinition is the plugin execution definition
type ExecutionDefinition struct {
	Target           string
	Runner           string
	WorkingDirectory string
	Environment      map[string]string
	Parameters       []ParameterMapping
}
