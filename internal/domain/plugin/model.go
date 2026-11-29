package plugin

// LoadIssueSeverity tells the UI how to present a load issue.
type LoadIssueSeverity string

const (
	// LoadIssueError means the plugin was skipped.
	LoadIssueError LoadIssueSeverity = "error"
	// LoadIssueWarning means the plugin loaded, but the user should know what happened to it.
	LoadIssueWarning LoadIssueSeverity = "warning"
)

// LoadIssue describes something that happened while loading one plugin, so the UI can tell the user.
type LoadIssue struct {
	// Plugin is the plugin id, or the directory name when the id itself cannot be read.
	Plugin string
	// Severity decides whether the plugin is usable (warning) or was skipped (error).
	Severity LoadIssueSeverity
	// Reason is a one-line human readable cause, e.g. "/form/uischema: got string, want object".
	Reason string
}

// Plugin is the domain aggregate root — the extension unit of the whole system
type Plugin struct {
	Metadata   PluginMetadata
	Navigation Navigation
	Form       FormDefinition
	Execution  ExecutionDefinition
	// Directory is the plugin's directory in the file system, used to read and write plugin-local files such as history.json.
	Directory string
}
