package filesystem

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cli-tool-center/tool-center/internal/domain/plugin"
)

// inlineForm is the smallest legal inline form used by the fixtures.
const inlineForm = `"form": {
    "schema": {
      "$schema": "https://json-schema.org/draft/2020-12/schema",
      "type": "object",
      "properties": {
        "name": { "type": "string" },
        "files": { "type": "array", "items": { "type": "string" } }
      }
    },
    "uischema": {
      "type": "VerticalLayout",
      "elements": [
        { "type": "Group", "label": "General", "elements": [{ "type": "Control", "scope": "#/properties/name" }] }
      ]
    }
  }`

func TestLoader_Load_ValidPlugin(t *testing.T) {
	dir := t.TempDir()

	// Create the plugin directory
	pluginDir := filepath.Join(dir, "test-plugin")
	mkDir(t, pluginDir)

	// Create a fake exe
	touchFile(t, filepath.Join(pluginDir, "tool.exe"))

	// Write plugin.json
	writeJSON(t, filepath.Join(pluginDir, "plugin.json"), map[string]any{
		"schemaVersion": "2.0",
		"id":            "test-plugin",
		"name":          "Test Plugin",
		"description":   "A test plugin",
		"version":       "1.0.0",
		"navigation": map[string]any{
			"group": []string{"Tools", "Test"},
		},
		"execution": map[string]any{
			"target": "./tool.exe",
		},
	})

	loader := newTestLoader(t)
	plugins, issues, err := loader.Load(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(issues) != 0 {
		t.Fatalf("unexpected load errors: %v", issues)
	}

	if len(plugins) != 1 {
		t.Fatalf("expected 1 plugin, got %d", len(plugins))
	}

	p := plugins[0]
	if p.Metadata.ID != "test-plugin" {
		t.Errorf("ID = %s, want test-plugin", p.Metadata.ID)
	}
	if p.Metadata.Name != "Test Plugin" {
		t.Errorf("Name = %s, want Test Plugin", p.Metadata.Name)
	}
	if p.Metadata.Version != "1.0.0" {
		t.Errorf("Version = %s, want 1.0.0", p.Metadata.Version)
	}
	if p.Execution.Target != filepath.Join(pluginDir, "tool.exe") {
		t.Errorf("Target = %s, want %s", p.Execution.Target, filepath.Join(pluginDir, "tool.exe"))
	}
	if len(p.Navigation.Group) != 2 || p.Navigation.Group[0] != "Tools" || p.Navigation.Group[1] != "Test" {
		t.Errorf("Navigation.Group = %v, want [Tools Test]", p.Navigation.Group)
	}
}

func TestLoader_Load_WithInlineForm(t *testing.T) {
	dir := t.TempDir()
	pluginDir := filepath.Join(dir, "schema-plugin")
	mkDir(t, pluginDir)
	touchFile(t, filepath.Join(pluginDir, "tool.exe"))

	// Raw literal so the property order under test is the one written, not map-sorted.
	raw := `{
  "schemaVersion": "2.0",
  "id": "schema-plugin",
  "name": "Schema Plugin",
  "navigation": { "group": ["Tools"] },
  ` + inlineForm + `,
  "execution": { "target": "./tool.exe" }
}`
	writeRaw(t, filepath.Join(pluginDir, "plugin.json"), raw)

	loader := newTestLoader(t)
	plugins, issues, err := loader.Load(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(issues) != 0 {
		t.Fatalf("unexpected load errors: %v", issues)
	}
	if len(plugins) != 1 {
		t.Fatalf("expected 1 plugin, got %d", len(plugins))
	}

	p := plugins[0]
	if len(p.Form.Schema) == 0 {
		t.Fatal("expected Schema to be set")
	}

	var schema map[string]any
	if err := json.Unmarshal(p.Form.Schema, &schema); err != nil {
		t.Fatalf("schema is not valid JSON: %v", err)
	}
	if schema["type"] != "object" {
		t.Errorf("schema type = %v, want 'object'", schema["type"])
	}

	// The whole point of RawMessage: the field order of properties must survive, because RJSF renders
	// fields in definition order whenever uischema does not override it.
	if order := propertyOrder(string(p.Form.Schema)); order == nil {
		t.Fatal("could not parse property order from schema bytes")
	} else if want := []string{"name", "files"}; len(order) != len(want) || order[0] != want[0] || order[1] != want[1] {
		t.Errorf("property order = %v, want %v", order, want)
	}

	if len(p.Form.UISchema) == 0 {
		t.Fatal("expected UISchema to be set")
	}
}

func TestLoader_Load_WithoutForm(t *testing.T) {
	dir := t.TempDir()
	pluginDir := filepath.Join(dir, "no-form")
	mkDir(t, pluginDir)
	touchFile(t, filepath.Join(pluginDir, "tool.exe"))
	writeJSON(t, filepath.Join(pluginDir, "plugin.json"), map[string]any{
		"schemaVersion": "2.0",
		"id":            "no-form",
		"name":          "No Form",
		"navigation":    map[string]any{"group": []string{"Tools"}},
		"execution":     map[string]any{"target": "./tool.exe"},
	})

	plugins, issues, err := newTestLoader(t).Load(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(issues) != 0 {
		t.Fatalf("unexpected load errors: %v", issues)
	}
	if len(plugins) != 1 || len(plugins[0].Form.Schema) != 0 {
		t.Fatalf("expected one plugin without a form, got %d", len(plugins))
	}
}

func TestLoader_Load_WithEnvironment(t *testing.T) {
	dir := t.TempDir()
	pluginDir := filepath.Join(dir, "env-plugin")
	mkDir(t, pluginDir)
	touchFile(t, filepath.Join(pluginDir, "tool.exe"))

	writeJSON(t, filepath.Join(pluginDir, "plugin.json"), map[string]any{
		"schemaVersion": "2.0",
		"id":            "env-plugin",
		"name":          "Env Plugin",
		"navigation":    map[string]any{"group": []string{"Tools"}},
		"execution": map[string]any{
			"target": "./tool.exe",
			"environment": map[string]string{
				"LOG_LEVEL": "debug",
				"MODE":      "test",
			},
		},
	})

	plugins, issues, err := newTestLoader(t).Load(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(issues) != 0 {
		t.Fatalf("unexpected load errors: %v", issues)
	}

	p := plugins[0]
	if p.Execution.Environment["LOG_LEVEL"] != "debug" {
		t.Errorf("LOG_LEVEL = %s, want debug", p.Execution.Environment["LOG_LEVEL"])
	}
	if p.Execution.Environment["MODE"] != "test" {
		t.Errorf("MODE = %s, want test", p.Execution.Environment["MODE"])
	}
}

func TestLoader_Load_WithParameters(t *testing.T) {
	dir := t.TempDir()
	pluginDir := filepath.Join(dir, "param-plugin")
	mkDir(t, pluginDir)
	touchFile(t, filepath.Join(pluginDir, "tool.exe"))

	writeJSON(t, filepath.Join(pluginDir, "plugin.json"), map[string]any{
		"schemaVersion": "2.0",
		"id":            "param-plugin",
		"name":          "Param Plugin",
		"navigation":    map[string]any{"group": []string{"Tools"}},
		"execution": map[string]any{
			"target": "./tool.exe",
			"parameters": []map[string]any{
				{"field": "project", "kind": "option", "flag": "--project"},
				{"field": "overwrite", "kind": "switch", "flag": "--overwrite"},
				{"field": "files", "kind": "argument-array"},
			},
		},
	})

	plugins, issues, err := newTestLoader(t).Load(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(issues) != 0 {
		t.Fatalf("unexpected load errors: %v", issues)
	}

	p := plugins[0]
	if len(p.Execution.Parameters) != 3 {
		t.Fatalf("expected 3 parameters, got %d", len(p.Execution.Parameters))
	}
	if p.Execution.Parameters[0].Field != "project" || p.Execution.Parameters[0].Flag != "--project" {
		t.Errorf("param[0] = %+v, want field=project flag=--project", p.Execution.Parameters[0])
	}
	if p.Execution.Parameters[1].Field != "overwrite" {
		t.Errorf("param[1].Field = %s, want overwrite", p.Execution.Parameters[1].Field)
	}
	if p.Execution.Parameters[2].Kind != "argument-array" {
		t.Errorf("param[2].Kind = %s, want argument-array", p.Execution.Parameters[2].Kind)
	}
}

func TestLoader_Load_MissingPluginJSON(t *testing.T) {
	dir := t.TempDir()
	plugins, issues, err := newTestLoader(t).Load(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(plugins) != 0 || len(issues) != 0 {
		t.Errorf("expected nothing loaded, got %d plugins / %d errors", len(plugins), len(issues))
	}
}

func TestLoader_Load_InvalidPluginJSON(t *testing.T) {
	dir := t.TempDir()
	pluginDir := filepath.Join(dir, "broken")
	mkDir(t, pluginDir)
	writeRaw(t, filepath.Join(pluginDir, "plugin.json"), "not json")

	plugins, issues, err := newTestLoader(t).Load(dir)
	if err != nil {
		t.Fatalf("should skip broken plugin, got error: %v", err)
	}
	if len(plugins) != 0 {
		t.Errorf("expected 0 plugins after skip, got %d", len(plugins))
	}
	if len(issues) != 1 {
		t.Fatalf("expected 1 load issue, got %d", len(issues))
	}
	// The id cannot be read, so the directory name identifies the plugin.
	if issues[0].Plugin != "broken" {
		t.Errorf("load error plugin = %q, want %q", issues[0].Plugin, "broken")
	}
	if issues[0].Reason == "" {
		t.Error("expected a non-empty reason")
	}
}

func TestLoader_Load_MissingRequiredFields(t *testing.T) {
	dir := t.TempDir()
	pluginDir := filepath.Join(dir, "incomplete")
	mkDir(t, pluginDir)
	touchFile(t, filepath.Join(pluginDir, "tool.exe"))

	// Missing id
	writeJSON(t, filepath.Join(pluginDir, "plugin.json"), map[string]any{
		"schemaVersion": "2.0",
		"name":          "No ID",
		"navigation":    map[string]any{"group": []string{"Tools"}},
		"execution":     map[string]any{"target": "./tool.exe"},
	})

	plugins, issues, err := newTestLoader(t).Load(dir)
	if err != nil {
		t.Fatalf("should skip invalid plugin: %v", err)
	}
	if len(plugins) != 0 {
		t.Errorf("expected 0 plugins, got %d", len(plugins))
	}
	if len(issues) != 1 || !strings.Contains(issues[0].Reason, "missing property 'id'") {
		t.Fatalf("expected a load issue about the missing id, got %v", issues)
	}
}

func TestLoader_Load_RejectsLegacySchemaVersion(t *testing.T) {
	dir := t.TempDir()
	pluginDir := filepath.Join(dir, "legacy")
	mkDir(t, pluginDir)
	touchFile(t, filepath.Join(pluginDir, "tool.exe"))
	writeJSON(t, filepath.Join(pluginDir, "plugin.json"), map[string]any{
		"schemaVersion": "1.0",
		"id":            "legacy",
		"name":          "Legacy",
		"navigation":    map[string]any{"group": []string{"Tools"}},
		"execution":     map[string]any{"target": "./tool.exe"},
	})

	plugins, issues, err := newTestLoader(t).Load(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(plugins) != 0 {
		t.Fatalf("expected the 1.0 plugin to be rejected, got %d", len(plugins))
	}
	if len(issues) != 1 || issues[0].Plugin != "legacy" {
		t.Fatalf("expected one load issue for legacy, got %v", issues)
	}
	if !strings.Contains(issues[0].Reason, "/schemaVersion") {
		t.Errorf("reason = %q, want it to point at /schemaVersion", issues[0].Reason)
	}
}

func TestLoader_Load_RejectsPathBasedForm(t *testing.T) {
	dir := t.TempDir()
	pluginDir := filepath.Join(dir, "old-layout")
	mkDir(t, pluginDir)
	touchFile(t, filepath.Join(pluginDir, "tool.exe"))
	// The pre-2.0 layout pointed at sibling files; that is no longer accepted.
	writeJSON(t, filepath.Join(pluginDir, "plugin.json"), map[string]any{
		"schemaVersion": "2.0",
		"id":            "old-layout",
		"name":          "Old Layout",
		"navigation":    map[string]any{"group": []string{"Tools"}},
		"form":          map[string]any{"schema": "./schema.json"},
		"execution":     map[string]any{"target": "./tool.exe"},
	})

	plugins, issues, err := newTestLoader(t).Load(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(plugins) != 0 {
		t.Fatalf("expected the path-based form to be rejected, got %d", len(plugins))
	}
	if len(issues) != 1 || !strings.Contains(issues[0].Reason, "/form/schema") {
		t.Fatalf("expected a load issue pointing at /form/schema, got %v", issues)
	}
}

func TestLoader_Load_RejectsInvalidFormSchema(t *testing.T) {
	dir := t.TempDir()
	pluginDir := filepath.Join(dir, "bad-form")
	mkDir(t, pluginDir)
	touchFile(t, filepath.Join(pluginDir, "tool.exe"))
	writeRaw(t, filepath.Join(pluginDir, "plugin.json"), `{
  "schemaVersion": "2.0",
  "id": "bad-form",
  "name": "Bad Form",
  "navigation": { "group": ["Tools"] },
  "form": { "schema": { "type": "nope" } },
  "execution": { "target": "./tool.exe" }
}`)

	plugins, issues, err := newTestLoader(t).Load(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(plugins) != 0 {
		t.Fatalf("expected the invalid inner schema to be rejected, got %d", len(plugins))
	}
	if len(issues) != 1 || !strings.Contains(issues[0].Reason, "form.schema") {
		t.Fatalf("expected a form.schema load issue, got %v", issues)
	}
}

func TestLoader_Load_RejectsUnknownKey(t *testing.T) {
	dir := t.TempDir()
	pluginDir := filepath.Join(dir, "typo")
	mkDir(t, pluginDir)
	touchFile(t, filepath.Join(pluginDir, "tool.exe"))
	writeJSON(t, filepath.Join(pluginDir, "plugin.json"), map[string]any{
		"schemaVersion": "2.0",
		"id":            "typo",
		"name":          "Typo",
		"navigation":    map[string]any{"group": []string{"Tools"}},
		"execution":     map[string]any{"target": "./tool.exe"},
		// typo of "execution": accepted silently before the schema was enforced
		"exectuion": map[string]any{"target": "./tool.exe"},
	})

	plugins, issues, err := newTestLoader(t).Load(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(plugins) != 0 || len(issues) != 1 {
		t.Fatalf("expected exactly one load issue, got %d plugins / %v", len(plugins), issues)
	}
}

func TestLoader_Load_MultiplePlugins(t *testing.T) {
	dir := t.TempDir()

	// Create two plugins
	for _, id := range []string{"plugin-a", "plugin-b"} {
		pDir := filepath.Join(dir, id)
		mkDir(t, pDir)
		touchFile(t, filepath.Join(pDir, "tool.exe"))
		writeJSON(t, filepath.Join(pDir, "plugin.json"), map[string]any{
			"schemaVersion": "2.0",
			"id":            id,
			"name":          id,
			"navigation":    map[string]any{"group": []string{"Tools"}},
			"execution":     map[string]any{"target": "./tool.exe"},
		})
	}

	plugins, issues, err := newTestLoader(t).Load(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(issues) != 0 {
		t.Fatalf("unexpected load errors: %v", issues)
	}
	if len(plugins) != 2 {
		t.Fatalf("expected 2 plugins, got %d", len(plugins))
	}
}

func TestLoader_Load_BrokenPluginDoesNotBlockOthers(t *testing.T) {
	dir := t.TempDir()

	goodDir := filepath.Join(dir, "good")
	mkDir(t, goodDir)
	touchFile(t, filepath.Join(goodDir, "tool.exe"))
	writeJSON(t, filepath.Join(goodDir, "plugin.json"), map[string]any{
		"schemaVersion": "2.0",
		"id":            "good",
		"name":          "Good",
		"navigation":    map[string]any{"group": []string{"Tools"}},
		"execution":     map[string]any{"target": "./tool.exe"},
	})

	badDir := filepath.Join(dir, "bad")
	mkDir(t, badDir)
	writeRaw(t, filepath.Join(badDir, "plugin.json"), "{")

	plugins, issues, err := newTestLoader(t).Load(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(plugins) != 1 || plugins[0].Metadata.ID != "good" {
		t.Fatalf("expected the good plugin to survive, got %d", len(plugins))
	}
	if len(issues) != 1 || issues[0].Plugin != "bad" {
		t.Fatalf("expected one load issue for bad, got %v", issues)
	}
}

func TestLoader_Load_SkipNonDirectories(t *testing.T) {
	dir := t.TempDir()

	// Create a file instead of a directory
	touchFile(t, filepath.Join(dir, "file.txt"))

	pluginDir := filepath.Join(dir, "valid-plugin")
	mkDir(t, pluginDir)
	touchFile(t, filepath.Join(pluginDir, "tool.exe"))
	writeJSON(t, filepath.Join(pluginDir, "plugin.json"), map[string]any{
		"schemaVersion": "2.0",
		"id":            "valid-plugin",
		"name":          "Valid",
		"navigation":    map[string]any{"group": []string{"Tools"}},
		"execution":     map[string]any{"target": "./tool.exe"},
	})

	plugins, issues, err := newTestLoader(t).Load(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(issues) != 0 {
		t.Fatalf("unexpected load errors: %v", issues)
	}
	if len(plugins) != 1 {
		t.Errorf("expected 1 plugin (skip file.txt), got %d", len(plugins))
	}
}

func TestLoader_Load_RepositoryPlugins(t *testing.T) {
	// Every plugin shipped in the repository must pass validation: this is the guard that keeps the
	// corpus and plugin.schema.json in sync.
	loader := newTestLoader(t)
	for _, platform := range []string{"windows-amd64", "linux-amd64", "darwin-arm64"} {
		dir := filepath.Join("..", "..", "..", "plugins", platform)
		if _, err := os.Stat(dir); err != nil {
			t.Fatalf("plugins dir %s: %v", dir, err)
		}
		plugins, issues, err := loader.Load(dir)
		if err != nil {
			t.Fatalf("%s: load: %v", platform, err)
		}
		if len(issues) != 0 {
			t.Errorf("%s: plugins reported issues: %v", platform, issues)
		}
		if len(plugins) == 0 {
			t.Errorf("%s: loaded no plugins", platform)
		}
		for _, p := range plugins {
			if p.Metadata.ID == "" || p.Execution.Target == "" {
				t.Errorf("%s: %s loaded without id or target", platform, p.Metadata.ID)
			}
			// The form header is rendered from metadata; a root-level title/description in the
			// field schema would make RJSF render a second heading and subtitle.
			var root map[string]json.RawMessage
			if err := json.Unmarshal(p.Form.Schema, &root); err != nil {
				t.Errorf("%s: %s: parse form schema: %v", platform, p.Metadata.ID, err)
				continue
			}
			for _, key := range []string{"title", "title_cn", "description", "description_cn"} {
				if _, ok := root[key]; ok {
					t.Errorf("%s: %s: form.schema root repeats metadata with %q", platform, p.Metadata.ID, key)
				}
			}
		}
	}

	// Platform copies share ids, so each id must appear once and every overwrite must be a warning
	// (never an error): the later platform copy replaces the earlier one.
	plugins, issues, err := loader.Load(filepath.Join("..", "..", "..", "plugins"))
	if err != nil {
		t.Fatalf("load plugins root: %v", err)
	}
	for _, issue := range issues {
		if issue.Severity != plugin.LoadIssueWarning {
			t.Errorf("plugins root: unexpected error issue: %v", issue)
		}
	}
	seen := make(map[string]bool)
	for _, p := range plugins {
		if seen[p.Metadata.ID] {
			t.Errorf("duplicate plugin id in result: %s", p.Metadata.ID)
		}
		seen[p.Metadata.ID] = true
	}
	if len(seen) == 0 {
		t.Error("plugins root: loaded no plugins")
	}
}

func TestLoader_Load_NestedDirectories(t *testing.T) {
	// The layout in between the plugin directory and plugin.json does not matter: the tree is walked
	// recursively and every plugin.json becomes one plugin.
	dir := t.TempDir()

	writePlugin(t, filepath.Join(dir, "flat"), "flat")
	writePlugin(t, filepath.Join(dir, "tools", "deep", "nested"), "nested")
	writePlugin(t, filepath.Join(dir, "a", "b", "c", "d"), "deeper")

	plugins, issues, err := newTestLoader(t).Load(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(issues) != 0 {
		t.Fatalf("unexpected load errors: %v", issues)
	}

	ids := make(map[string]string)
	for _, p := range plugins {
		ids[p.Metadata.ID] = p.Directory
	}
	if len(ids) != 3 {
		t.Fatalf("expected 3 plugins, got %d: %v", len(ids), ids)
	}
	if ids["flat"] != filepath.Join(dir, "flat") {
		t.Errorf("flat directory = %s", ids["flat"])
	}
	if ids["nested"] != filepath.Join(dir, "tools", "deep", "nested") {
		t.Errorf("nested directory = %s", ids["nested"])
	}
	if ids["deeper"] != filepath.Join(dir, "a", "b", "c", "d") {
		t.Errorf("deeper directory = %s", ids["deeper"])
	}
}

func TestLoader_Load_IgnoresDirectoriesWithoutPluginJSON(t *testing.T) {
	dir := t.TempDir()
	mkDir(t, filepath.Join(dir, "assets", "icons"))
	writeRaw(t, filepath.Join(dir, "assets", "notes.txt"), "not a plugin")
	writePlugin(t, filepath.Join(dir, "real"), "real")

	plugins, issues, err := newTestLoader(t).Load(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// A directory without plugin.json is simply not a plugin, not a load failure.
	if len(issues) != 0 {
		t.Fatalf("expected no load errors, got %v", issues)
	}
	if len(plugins) != 1 || plugins[0].Metadata.ID != "real" {
		t.Fatalf("expected only the real plugin, got %d", len(plugins))
	}
}

func TestLoader_Load_DuplicateIDsLastWins(t *testing.T) {
	dir := t.TempDir()
	writePlugin(t, filepath.Join(dir, "first"), "same-id")
	writePlugin(t, filepath.Join(dir, "second"), "same-id")

	plugins, issues, err := newTestLoader(t).Load(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(plugins) != 1 {
		t.Fatalf("expected one plugin after the overwrite, got %d", len(plugins))
	}
	// Walk order is lexical, so the later directory wins.
	if plugins[0].Directory != filepath.Join(dir, "second") {
		t.Errorf("kept %s, want the last definition", plugins[0].Directory)
	}

	// The overwrite must be reported as a warning, not as a load error.
	if len(issues) != 1 {
		t.Fatalf("expected one issue for the overwrite, got %v", issues)
	}
	issue := issues[0]
	if issue.Severity != plugin.LoadIssueWarning {
		t.Errorf("severity = %q, want %q", issue.Severity, plugin.LoadIssueWarning)
	}
	if issue.Plugin != "same-id" {
		t.Errorf("plugin = %q, want same-id", issue.Plugin)
	}
	// The reason names both definitions, relative to the scanned root.
	if !strings.Contains(issue.Reason, "second/plugin.json replaced first/plugin.json") {
		t.Errorf("reason = %q, want it to name both definitions", issue.Reason)
	}
}

func TestLoader_Load_SkipsHiddenDirectories(t *testing.T) {
	dir := t.TempDir()
	writePlugin(t, filepath.Join(dir, ".git", "vendor"), "hidden")
	writePlugin(t, filepath.Join(dir, "visible"), "visible")

	plugins, _, err := newTestLoader(t).Load(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(plugins) != 1 || plugins[0].Metadata.ID != "visible" {
		t.Fatalf("expected the hidden directory to be skipped, got %d", len(plugins))
	}
}

// writePlugin writes a minimal valid plugin at <dir>/plugin.json with the given id.
func writePlugin(t *testing.T, dir, id string) {
	t.Helper()
	mkDir(t, dir)
	writeJSON(t, filepath.Join(dir, "plugin.json"), map[string]any{
		"schemaVersion": "2.0",
		"id":            id,
		"name":          id,
		"navigation":    map[string]any{"group": []string{"Tools"}},
		"execution":     map[string]any{"target": "./tool.exe"},
	})
}

// propertyOrder extracts the field names under properties from the schema JSON bytes in order of appearance,
// without going through a map (avoiding alphabetical order); used to verify RawMessage preserves file-defined order.
func propertyOrder(schemaJSON string) []string {
	dec := json.NewDecoder(strings.NewReader(schemaJSON))
	tok, err := dec.Token()
	if err != nil {
		return nil
	}
	if d, ok := tok.(json.Delim); !ok || d != '{' {
		return nil
	}
	for {
		key, err := dec.Token()
		if err != nil {
			return nil
		}
		if d, ok := key.(json.Delim); ok && d == '}' {
			return nil
		}
		keyStr, _ := key.(string)
		if keyStr == "properties" {
			// Enter the properties object
			t, err := dec.Token()
			if err != nil {
				return nil
			}
			d, ok := t.(json.Delim)
			if !ok || d != '{' {
				return nil
			}
			var order []string
			for {
				name, err := dec.Token()
				if err != nil {
					return nil
				}
				if d, ok := name.(json.Delim); ok && d == '}' {
					return order
				}
				ns, _ := name.(string)
				order = append(order, ns)
				// Skip the value of this field
				var v any
				if err := dec.Decode(&v); err != nil {
					return nil
				}
			}
		}
		// Skip values of fields other than properties
		var v any
		if err := dec.Decode(&v); err != nil {
			return nil
		}
	}
}

// helpers
func newTestLoader(t *testing.T) *Loader {
	t.Helper()
	schema, err := os.ReadFile(filepath.Join("..", "..", "..", "plugins", "plugin.schema.json"))
	if err != nil {
		t.Fatalf("read plugin.schema.json: %v", err)
	}
	loader, err := NewLoader(schema)
	if err != nil {
		t.Fatalf("NewLoader: %v", err)
	}
	return loader
}

func mkDir(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(path, 0755); err != nil {
		t.Fatal(err)
	}
}

func touchFile(t *testing.T, path string) {
	t.Helper()
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	f.Close()
}

func writeJSON(t *testing.T, path string, data map[string]any) {
	t.Helper()
	b, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, b, 0644); err != nil {
		t.Fatal(err)
	}
}

func writeRaw(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
}
