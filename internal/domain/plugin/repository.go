package plugin

// PluginRepository is the plugin repository interface
type PluginRepository interface {
	Get(id string) (*Plugin, error)
	List() ([]*Plugin, error)
	Save(plugin *Plugin) error
	Delete(id string) error
}
