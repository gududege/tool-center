package filesystem

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"github.com/santhosh-tekuri/jsonschema/v6"

	"github.com/cli-tool-center/tool-center/internal/domain/plugin"
)

// pluginSchemaURL is the resource name the embedded meta-schema is registered under.
const pluginSchemaURL = "plugin.schema.json"

// pluginFileName is the file that marks a directory as a plugin.
const pluginFileName = "plugin.json"

// formSchemaURL is the resource name used to compile one plugin's inline form schema.
const formSchemaURL = "form.schema.json"

// PluginConfig is the root structure of plugin.json
type PluginConfig struct {
	SchemaVersion string            `json:"schemaVersion"`
	ID            string            `json:"id"`
	Name          string            `json:"name"`
	NameCn        string            `json:"name_cn,omitempty"`
	Description   string            `json:"description,omitempty"`
	DescriptionCn string            `json:"description_cn,omitempty"`
	Version       string            `json:"version,omitempty"`
	Navigation    *NavigationConfig `json:"navigation"`
	Form          *FormConfig       `json:"form,omitempty"`
	Execution     *ExecutionConfig  `json:"execution"`
}

type NavigationConfig struct {
	Group   []string `json:"group"`
	GroupCn []string `json:"group_cn,omitempty"`
}

// FormConfig carries the form definition inline. Both members are raw JSON objects, so key order
// survives the trip to the frontend unchanged (see plugin.FormDefinition).
type FormConfig struct {
	Schema   json.RawMessage `json:"schema"`
	UISchema json.RawMessage `json:"uischema,omitempty"`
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

// pluginLoadError carries the plugin name alongside the cause so Load can report it to the UI.
type pluginLoadError struct {
	plugin string
	reason string
}

func (e *pluginLoadError) Error() string { return e.plugin + ": " + e.reason }

func failPlugin(pluginName, format string, args ...any) error {
	return &pluginLoadError{plugin: pluginName, reason: fmt.Sprintf(format, args...)}
}

// Loader is a filesystem plugin loader
type Loader struct {
	// schema is the compiled meta-schema every plugin.json is validated against.
	schema *jsonschema.Schema
}

// NewLoader creates a plugin loader that validates every plugin.json against the embedded
// plugin.schema.json. The schema is compiled once, at startup.
func NewLoader(pluginSchema []byte) (*Loader, error) {
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(pluginSchema))
	if err != nil {
		return nil, fmt.Errorf("parse embedded plugin schema: %w", err)
	}
	compiler := jsonschema.NewCompiler()
	if err := compiler.AddResource(pluginSchemaURL, doc); err != nil {
		return nil, fmt.Errorf("add embedded plugin schema: %w", err)
	}
	schema, err := compiler.Compile(pluginSchemaURL)
	if err != nil {
		return nil, fmt.Errorf("compile embedded plugin schema: %w", err)
	}
	return &Loader{schema: schema}, nil
}

// Load scans the plugin directory and loads every plugin.json found beneath it.
//
// The directory tree is walked recursively and the layout in between is irrelevant: any directory
// whose plugin.json validates becomes one plugin. Directories without a plugin.json are ignored
// (they are not plugins). A plugin whose configuration fails validation is skipped and reported as
// an error issue without preventing the others from loading; when several plugin.json files declare
// the same id, the last one found wins and the overwrite is reported as a warning issue.
func (l *Loader) Load(dir string) ([]*plugin.Plugin, []plugin.LoadIssue, error) {
	info, err := os.Stat(dir)
	if err != nil {
		return nil, nil, fmt.Errorf("read plugins dir %s: %w", dir, err)
	}
	if !info.IsDir() {
		return nil, nil, fmt.Errorf("plugins path %s is not a directory", dir)
	}

	var plugins []*plugin.Plugin
	var issues []plugin.LoadIssue
	// index/sources let a later definition replace an earlier one with the same id, in place.
	index := make(map[string]int)
	sources := make(map[string]string)

	walkErr := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			// Unreadable entry: leave it alone and keep walking the rest of the tree.
			slog.Warn("skip unreadable plugin path", "path", path, "error", walkErr)
			return nil
		}
		if entry.IsDir() {
			// Hidden directories (.git, caches, ...) never hold plugins and can be large.
			if path != dir && strings.HasPrefix(entry.Name(), ".") {
				return fs.SkipDir
			}
			return nil
		}
		if entry.Name() != pluginFileName {
			return nil
		}

		pluginDir := filepath.Dir(path)
		p, loadErr := l.loadPlugin(pluginDir)
		if loadErr != nil {
			slog.Warn("skip plugin", "path", path, "error", loadErr)
			issues = append(issues, toIssue(filepath.Base(pluginDir), plugin.LoadIssueError, loadErr))
			return nil
		}

		id := p.Metadata.ID
		if i, ok := index[id]; ok {
			previous := sources[id]
			plugins[i] = p
			sources[id] = path
			slog.Info("plugin overwritten", "id", id, "path", path, "previous", previous)
			issues = append(issues, plugin.LoadIssue{
				Plugin:   id,
				Severity: plugin.LoadIssueWarning,
				Reason: fmt.Sprintf("%s replaced %s",
					relativeTo(dir, path), relativeTo(dir, previous)),
			})
			return nil
		}
		index[id] = len(plugins)
		sources[id] = path
		plugins = append(plugins, p)
		return nil
	})
	if walkErr != nil {
		return nil, nil, fmt.Errorf("walk plugins dir %s: %w", dir, walkErr)
	}
	return plugins, issues, nil
}

// relativeTo renders a path the way the UI wants to show it: relative to the scanned root when inside it.
func relativeTo(root, path string) string {
	if rel, err := filepath.Rel(root, path); err == nil {
		return filepath.ToSlash(rel)
	}
	return filepath.ToSlash(path)
}

// toIssue extracts the plugin name collected while loading; untagged errors fall back to the directory name.
func toIssue(dirName string, severity plugin.LoadIssueSeverity, err error) plugin.LoadIssue {
	var ple *pluginLoadError
	if errors.As(err, &ple) {
		return plugin.LoadIssue{Plugin: ple.plugin, Severity: severity, Reason: ple.reason}
	}
	return plugin.LoadIssue{Plugin: dirName, Severity: severity, Reason: err.Error()}
}

// loadPlugin loads a single plugin
func (l *Loader) loadPlugin(pluginDir string) (*plugin.Plugin, error) {
	dirName := filepath.Base(pluginDir)
	data, err := os.ReadFile(filepath.Join(pluginDir, pluginFileName))
	if err != nil {
		return nil, failPlugin(dirName, "read plugin.json: %v", err)
	}

	var cfg PluginConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, failPlugin(dirName, "parse plugin.json: %v", err)
	}
	name := cfg.ID
	if name == "" {
		name = dirName
	}

	// Validate against the embedded meta-schema. This subsumes the structural checks that used to be
	// hand-written here (id / name / execution.target presence, form.schema being an object).
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(data))
	if err != nil {
		return nil, failPlugin(name, "parse plugin.json: %v", err)
	}
	if err := l.schema.Validate(doc); err != nil {
		return nil, failPlugin(name, "%s", firstIssue(err))
	}

	p := &plugin.Plugin{
		Metadata: plugin.PluginMetadata{
			ID:            cfg.ID,
			Name:          cfg.Name,
			NameCn:        cfg.NameCn,
			Description:   cfg.Description,
			DescriptionCn: cfg.DescriptionCn,
			Version:       cfg.Version,
		},
		Directory: pluginDir,
	}

	// Navigation
	if cfg.Navigation != nil {
		p.Navigation = plugin.Navigation{
			Group:   cfg.Navigation.Group,
			GroupCn: cfg.Navigation.GroupCn,
		}
	} else {
		p.Navigation = plugin.Navigation{Group: []string{cfg.Name}}
	}

	// Form
	if cfg.Form != nil && len(cfg.Form.Schema) > 0 {
		if err := compileFormSchema(cfg.Form.Schema); err != nil {
			return nil, failPlugin(name, "form.schema is not a valid JSON Schema: %s", firstIssue(err))
		}
		// Raw bytes are kept verbatim so the frontend sees the definition order of properties.
		p.Form.Schema = cfg.Form.Schema
		p.Form.UISchema = cfg.Form.UISchema
		warnFormMismatches(name, cfg)
	}

	// Execution
	if cfg.Execution == nil {
		return nil, failPlugin(name, "execution is required")
	}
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

	return p, nil
}

// compileFormSchema checks that the inline schema is itself a legal JSON Schema, so that a typo in
// a keyword is reported at load time instead of breaking the rendered form later.
func compileFormSchema(raw json.RawMessage) error {
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
	if err != nil {
		return err
	}
	compiler := jsonschema.NewCompiler()
	if err := compiler.AddResource(formSchemaURL, doc); err != nil {
		return err
	}
	_, err = compiler.Compile(formSchemaURL)
	return err
}

// firstIssue reduces a validation error to a single line: the deepest cause, prefixed with its JSON pointer.
func firstIssue(err error) string {
	// A schema that is itself invalid is reported wrapped; look at the underlying violation.
	var sve *jsonschema.SchemaValidationError
	if errors.As(err, &sve) {
		err = sve.Err
	}
	var ve *jsonschema.ValidationError
	if errors.As(err, &ve) {
		for len(ve.Causes) > 0 {
			ve = ve.Causes[0]
		}
		msg := collapse(stripLocation(ve.Error()))
		if len(ve.InstanceLocation) == 0 {
			return msg
		}
		return "/" + strings.Join(ve.InstanceLocation, "/") + ": " + msg
	}
	return collapse(err.Error())
}

// stripLocation drops the "at '<pointer>': " prefix jsonschema adds, because firstIssue prefixes the pointer itself.
func stripLocation(msg string) string {
	if !strings.HasPrefix(msg, "at '") {
		return msg
	}
	if idx := strings.Index(msg, "': "); idx > 0 {
		return msg[idx+3:]
	}
	return msg
}

func collapse(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// warnFormMismatches reports fields that the form and the CLI mapping disagree about. These are
// authoring mistakes, not load failures: the plugin still runs with the fields it can resolve.
func warnFormMismatches(name string, cfg PluginConfig) {
	known := map[string]struct{}{}
	var doc any
	if err := json.Unmarshal(cfg.Form.Schema, &doc); err == nil {
		collectPropertyNames(doc, known)
	}

	if cfg.Execution != nil {
		for _, param := range cfg.Execution.Parameters {
			if _, ok := known[param.Field]; !ok && param.Field != "" {
				slog.Warn("plugin parameter has no matching form field", "plugin", name, "field", param.Field)
			}
		}
	}

	for _, scope := range collectScopes(cfg.Form.UISchema) {
		field := ""
		if rest, ok := strings.CutPrefix(scope, "#/properties/"); ok {
			field, _, _ = strings.Cut(rest, "/")
		}
		if field == "" {
			continue
		}
		if _, ok := known[field]; !ok {
			slog.Warn("uischema scope has no matching form field", "plugin", name, "scope", scope)
		}
	}
}

// collectPropertyNames gathers every key declared under any "properties" object, including the ones
// nested in dependencies / oneOf branches.
func collectPropertyNames(node any, out map[string]struct{}) {
	switch typed := node.(type) {
	case map[string]any:
		if props, ok := typed["properties"].(map[string]any); ok {
			for key := range props {
				out[key] = struct{}{}
			}
		}
		for _, value := range typed {
			collectPropertyNames(value, out)
		}
	case []any:
		for _, value := range typed {
			collectPropertyNames(value, out)
		}
	}
}

// collectScopes walks the JSON Forms layout and returns every Control scope it references.
func collectScopes(raw json.RawMessage) []string {
	if len(raw) == 0 {
		return nil
	}
	var root any
	if err := json.Unmarshal(raw, &root); err != nil {
		return nil
	}
	var scopes []string
	var walk func(any)
	walk = func(node any) {
		switch typed := node.(type) {
		case map[string]any:
			if scope, ok := typed["scope"].(string); ok {
				scopes = append(scopes, scope)
			}
			for _, value := range typed {
				walk(value)
			}
		case []any:
			for _, value := range typed {
				walk(value)
			}
		}
	}
	walk(root)
	return scopes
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
