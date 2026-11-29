package plugin

// PluginMetadata is the plugin metadata
type PluginMetadata struct {
	ID          string
	Name        string
	NameCn      string // Chinese name
	Description string
	DescriptionCn string // Chinese description
	Version     string
	Author      string
	Homepage    string
	Icon        string
}
