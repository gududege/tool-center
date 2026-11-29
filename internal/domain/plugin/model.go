package plugin

// Plugin is the domain aggregate root — the extension unit of the whole system
type Plugin struct {
	Metadata   PluginMetadata
	Navigation Navigation
	Form       FormDefinition
	Execution  ExecutionDefinition
	// Directory is the plugin's directory in the file system, used to read and write plugin-local files such as history.json.
	Directory string
}
