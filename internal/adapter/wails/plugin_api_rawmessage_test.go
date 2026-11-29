package wails

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	domainPlugin "github.com/cli-tool-center/tool-center/internal/domain/plugin"
	"github.com/cli-tool-center/tool-center/internal/infrastructure/filesystem"
)

// callbackMessage replicates the structure Wails dispatcher uses to return results:
// in internal/frontend/dispatcher/calls.go, CallbackMessage.Result is interface{},
// so *PluginDto is placed into interface{} and then json.Marshal'ed -- that is the JSON the frontend receives.
// This test verifies that json.RawMessage stays a raw JSON object (not base64) on this path,
// and that the order of schema properties fields matches the source file.
type callbackMessage struct {
	CallbackID string      `json:"callbackID"`
	Result     interface{} `json:"result"`
	Err        string      `json:"err,omitempty"`
}

// loadTiaExport loads the real tia-export plugin and returns the full domain Plugin.
func loadTiaExport(t *testing.T) *domainPlugin.Plugin {
	t.Helper()
	// The plugins directory is relative to the repository root. go test's working directory is the package directory.
	dir, err := filepath.Abs(filepath.Join("..", "..", "..", "plugins", "windows-amd64"))
	if err != nil {
		t.Fatal(err)
	}
	schemaPath, err := filepath.Abs(filepath.Join("..", "..", "..", "plugins", "plugin.schema.json"))
	if err != nil {
		t.Fatal(err)
	}
	schema, err := os.ReadFile(schemaPath)
	if err != nil {
		t.Fatalf("read plugin.schema.json: %v", err)
	}
	loader, err := filesystem.NewLoader(schema)
	if err != nil {
		t.Fatalf("new loader: %v", err)
	}
	plugins, issues, err := loader.Load(dir)
	if err != nil {
		t.Fatalf("load plugins: %v", err)
	}
	if len(issues) != 0 {
		t.Fatalf("real plugins reported issues: %v", issues)
	}
	for _, p := range plugins {
		if p.Metadata.ID == "tia-export" {
			return p
		}
	}
	t.Fatal("tia-export plugin not found in plugins/")
	return nil
}

// TestPluginDto_RawMessageSurvivesWailsMarshal verifies end-to-end serialization:
// pluginToFull -> *PluginDto placed into callbackMessage.Result(interface{}) -> json.Marshal;
// in the resulting JSON, form.schema must be a nested object (not a base64 string),
// and the properties field order must be indir, outdir, exportMode, ... (matching plugin.json).
func TestPluginDto_RawMessageSurvivesWailsMarshal(t *testing.T) {
	p := loadTiaExport(t)
	dto := pluginToFull(p)

	// Replicate the serialization path Wails dispatcher uses to return results.
	msg := callbackMessage{CallbackID: "cb1", Result: &dto}
	out, err := json.Marshal(msg)
	if err != nil {
		t.Fatalf("marshal callbackMessage: %v", err)
	}
	jsonStr := string(out)

	// 1) schema must be an object, not a base64 string. base64 contains only A-Za-z0-9+/=,
	//    while an object starts with {"$schema":... or {"type":... . form.schema carries a $schema field,
	//    so look for the properties object header here.
	schemaObjIdx := strings.Index(jsonStr, `"schema":{"$schema":`)
	if schemaObjIdx < 0 {
		schemaObjIdx = strings.Index(jsonStr, `"schema":{"type":`)
	}
	if schemaObjIdx < 0 {
		// It may be base64 -- take 120 characters around the schema field value to help diagnose.
		i := strings.Index(jsonStr, `"schema":"`)
		if i >= 0 {
			end := i + 120
			if end > len(jsonStr) {
				end = len(jsonStr)
			}
			t.Fatalf("schema passthrough failed: the frontend would receive base64 instead of an object. Fragment: %s", jsonStr[i:end])
		}
		t.Fatalf("schema object not found in result JSON. First 400 characters of the full fragment: %s", trunc(jsonStr, 400))
	}

	// 2) properties field order must preserve the order defined in plugin.json.
	//    Use a json.Decoder token stream to extract the properties key order from the schema sub-object,
	//    without going through a map (maps sort alphabetically).
	//    First extract the outer callbackMessage.result.form.schema.
	var top struct {
		Result struct {
			Form struct {
				Schema json.RawMessage `json:"schema"`
			} `json:"form"`
		} `json:"result"`
	}
	if err := json.Unmarshal(out, &top); err != nil {
		t.Fatalf("unmarshal back: %v", err)
	}
	order := propertyOrderFromBytes(t, top.Result.Form.Schema)

	want := []string{
		"indir", "outdir", "exportMode", "keepFolderStructure", "incrementalUpdate", "maxWorkers",
		"projectFilter", "sclFormat", "stlFormat", "ladFormat", "dbFormat",
		"udtFormat", "safetyDbFormat", "safetyUdtFormat", "umacUser", "umacPassword",
		"portalMode", "logfile", "loglevel",
	}
	if len(order) != len(want) {
		t.Fatalf("property count = %d, want %d; got %v", len(order), len(want), order)
	}
	for i, w := range want {
		if order[i] != w {
			t.Errorf("property[%d] = %q, want %q (full order: %v)", i, order[i], w, order)
		}
	}

	// 3) The enum field (sclFormat) must be present as an object, ensuring the frontend select widget can get enumOptions.
	if !strings.Contains(jsonStr, `"enum":["ExternalSource","SimaticML","SimaticSD"]`) {
		// Field order may be preserved by JSON.Marshal (RawMessage as-is); the enum array should also appear as-is.
		t.Errorf("sclFormat enum array did not appear as-is in the serialized result; this may affect frontend select rendering")
	}
}

func trunc(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}

// propertyOrderFromBytes uses a json.Decoder token stream to extract the field names under
// properties from the schema bytes in order of appearance, without going through a map (avoiding alphabetical order).
func propertyOrderFromBytes(t *testing.T, schemaJSON []byte) []string {
	t.Helper()
	dec := json.NewDecoder(strings.NewReader(string(schemaJSON)))
	tok, err := dec.Token()
	if err != nil {
		t.Fatalf("first token: %v", err)
	}
	if d, ok := tok.(json.Delim); !ok || d != '{' {
		t.Fatalf("schema top level is not an object: %v", tok)
	}
	for {
		key, err := dec.Token()
		if err != nil {
			t.Fatalf("next key: %v", err)
		}
		if d, ok := key.(json.Delim); ok && d == '}' {
			return nil
		}
		keyStr, _ := key.(string)
		if keyStr == "properties" {
			tt, err := dec.Token()
			if err != nil {
				t.Fatalf("properties open: %v", err)
			}
			d, ok := tt.(json.Delim)
			if !ok || d != '{' {
				t.Fatalf("properties is not an object: %v", tt)
			}
			var order []string
			for {
				name, err := dec.Token()
				if err != nil {
					t.Fatalf("property name: %v", err)
				}
				if d, ok := name.(json.Delim); ok && d == '}' {
					return order
				}
				ns, _ := name.(string)
				order = append(order, ns)
				var v any
				if err := dec.Decode(&v); err != nil {
					t.Fatalf("skip property value: %v", err)
				}
			}
		}
		// Skip values of fields other than properties.
		var v any
		if err := dec.Decode(&v); err != nil {
			t.Fatalf("skip value: %v", err)
		}
	}
}

// Avoid unused import errors.
