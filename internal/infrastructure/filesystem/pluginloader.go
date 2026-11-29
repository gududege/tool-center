package filesystem

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/cli-tool-center/tool-center/internal/domain/plugin"
)

// PluginConfig is the root structure of plugin.json
type PluginConfig struct {
	SchemaVersion string            `json:"schemaVersion"`
	ID            string            `json:"id"`
	Name          string            `json:"name"`
	NameCn        string            `json:"name_cn,omitempty"`
	Description   string            `json:"description,omitempty"`
	DescriptionCn string            `json:"description_cn,omitempty"`
	Version       string            `json:"version,omitempty"`
	Author        string            `json:"author,omitempty"`
	Homepage      string            `json:"homepage,omitempty"`
	Icon          string            `json:"icon,omitempty"`
	Navigation    *NavigationConfig `json:"navigation"`
	Form          *FormConfig       `json:"form,omitempty"`
	Execution     *ExecutionConfig  `json:"execution"`
}

type NavigationConfig struct {
	Group   []string `json:"group"`
	GroupCn []string `json:"group_cn,omitempty"`
	Order   int      `json:"order"`
}

type FormConfig struct {
	Schema   string `json:"schema"`
	UISchema string `json:"uischema,omitempty"`
}

type ExecutionConfig struct {
	Target           string            `json:"target"`
	Runner           string            `json:"runner,omitempty"`
	WorkingDirectory string            `json:"workingDirectory,omitempty"`
	Environment      map[string]string `json:"environment,omitempty"`
	Parameters       []ParameterConfig `json:"parameters,omitempty"`
}

type ParameterConfig struct {
	Field        string `json:"field"`
	Kind         string `json:"kind"`
	Flag         string `json:"flag,omitempty"`
	Style        string `json:"style,omitempty"`
	Separator    string `json:"separator,omitempty"`
	TrueFlag     string `json:"trueFlag,omitempty"`
	FalseFlag    string `json:"falseFlag,omitempty"`
	DefaultValue any    `json:"defaultValue,omitempty"`
}

// Loader is a filesystem plugin loader
type Loader struct{}

// NewLoader creates a plugin loader
func NewLoader() *Loader {
	return &Loader{}
}

// Load scans and loads all plugins under the plugins directory
func (l *Loader) Load(dir string) ([]*plugin.Plugin, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("read plugins dir %s: %w", dir, err)
	}

	var plugins []*plugin.Plugin
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		p, err := l.loadPlugin(filepath.Join(dir, entry.Name()))
		if err != nil {
			// A single plugin failing to load does not affect other plugins
			fmt.Fprintf(os.Stderr, "warn: skip plugin %s: %v\n", entry.Name(), err)
			continue
		}
		plugins = append(plugins, p)
	}
	return plugins, nil
}

// loadPlugin loads a single plugin
func (l *Loader) loadPlugin(pluginDir string) (*plugin.Plugin, error) {
	configPath := filepath.Join(pluginDir, "plugin.json")
	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("read plugin.json: %w", err)
	}

	var cfg PluginConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse plugin.json: %w", err)
	}

	if cfg.ID == "" || cfg.Name == "" {
		return nil, fmt.Errorf("plugin id and name are required")
	}

	p := &plugin.Plugin{
		Metadata: plugin.PluginMetadata{
			ID:            cfg.ID,
			Name:          cfg.Name,
			NameCn:        cfg.NameCn,
			Description:   cfg.Description,
			DescriptionCn: cfg.DescriptionCn,
			Version:       cfg.Version,
			Author:        cfg.Author,
			Homepage:      cfg.Homepage,
		},
		Directory: pluginDir,
	}

	// Navigation
	if cfg.Navigation != nil {
		p.Navigation = plugin.Navigation{
			Group:   cfg.Navigation.Group,
			GroupCn: cfg.Navigation.GroupCn,
			Order:   cfg.Navigation.Order,
		}
	} else {
		p.Navigation = plugin.Navigation{
			Group: []string{cfg.Name},
			Order: 999,
		}
	}

	// Icon
	if cfg.Icon != "" {
		p.Metadata.Icon = l.resolvePath(pluginDir, cfg.Icon)
	}

	// Form
	if cfg.Form != nil {
		p.Form.SchemaPath = l.resolvePath(pluginDir, cfg.Form.Schema)
		p.Form.UISchemaPath = l.resolvePath(pluginDir, cfg.Form.UISchema)

		// Load schema.json
		// Store the raw bytes directly (json.RawMessage) to avoid map serialization reordering fields alphabetically.
		if p.Form.SchemaPath != "" {
			schemaData, err := os.ReadFile(p.Form.SchemaPath)
			if err != nil {
				return nil, fmt.Errorf("read schema: %w", err)
			}
			if !json.Valid(schemaData) {
				return nil, fmt.Errorf("parse schema: invalid JSON")
			}
			p.Form.Schema = json.RawMessage(schemaData)
		}

		// Load uischema.json
		if p.Form.UISchemaPath != "" {
			uiData, err := os.ReadFile(p.Form.UISchemaPath)
			if err == nil && json.Valid(uiData) {
				p.Form.UISchema = json.RawMessage(uiData)
			}
		}
	}

	// Execution
	if cfg.Execution != nil {
		p.Execution.Target = l.resolvePath(pluginDir, cfg.Execution.Target)
		p.Execution.Runner = cfg.Execution.Runner
		if p.Execution.Runner == "" {
			p.Execution.Runner = "binary"
		}
		p.Execution.WorkingDirectory = cfg.Execution.WorkingDirectory
		p.Execution.Environment = cfg.Execution.Environment

		for _, param := range cfg.Execution.Parameters {
			mapping := plugin.ParameterMapping{
				Field:        param.Field,
				Kind:         plugin.ParameterKind(param.Kind),
				Flag:         param.Flag,
				Style:        param.Style,
				Separator:    param.Separator,
				TrueFlag:     param.TrueFlag,
				FalseFlag:    param.FalseFlag,
				DefaultValue: param.DefaultValue,
			}
			p.Execution.Parameters = append(p.Execution.Parameters, mapping)
		}
	}

	if p.Execution.Target == "" {
		return nil, fmt.Errorf("plugin %s: target is required", cfg.ID)
	}

	return p, nil
}

// resolvePath resolves a path (relative paths are supported)
func (l *Loader) resolvePath(baseDir, path string) string {
	if path == "" {
		return ""
	}
	if filepath.IsAbs(path) {
		return path
	}
	return filepath.Join(baseDir, path)
}
