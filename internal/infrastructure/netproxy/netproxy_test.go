package netproxy

import (
	"strings"
	"testing"

	"github.com/gududege/tool-center/internal/domain/settings"
)

func envLookup(env []string, key string) (string, bool) {
	for _, entry := range env {
		name, value, ok := strings.Cut(entry, "=")
		if ok && name == key {
			return value, true
		}
	}
	return "", false
}

func TestCandidateURLs(t *testing.T) {
	cfg := settings.RegistryProxySettings{
		Mode:           settings.ProxyModeGitHub,
		GitHubPrefixes: []string{"https://a.example/", "https://b.example"},
	}.Normalized()

	address := "https://raw.githubusercontent.com/o/r/main/registry.json"
	got := CandidateURLs(address, cfg)
	want := []string{
		"https://a.example/https://raw.githubusercontent.com/o/r/main/registry.json",
		"https://b.example/https://raw.githubusercontent.com/o/r/main/registry.json",
	}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("candidate %d = %q, want %q", i, got[i], want[i])
		}
	}

	if got := CandidateURLs("https://example.com/registry.json", cfg); len(got) != 1 || got[0] != "https://example.com/registry.json" {
		t.Errorf("non-GitHub URL must not be rewritten, got %v", got)
	}

	direct := settings.RegistryProxySettings{Mode: settings.ProxyModeNone}
	if got := CandidateURLs(address, direct); len(got) != 1 || got[0] != address {
		t.Errorf("none mode must keep the original URL, got %v", got)
	}

	already := "https://a.example/" + address
	if got := CandidateURLs(already, cfg); len(got) != 1 || got[0] != already {
		t.Errorf("already-prefixed URL must not be prefixed again, got %v", got)
	}
}

func TestApplyEnvNoneStripsInheritedProxy(t *testing.T) {
	base := []string{
		"PATH=/bin",
		"KEEP=1",
		"HTTP_PROXY=http://old:1",
		"https_proxy=http://old:1",
		"ALL_PROXY=socks5://old:2",
		"NO_PROXY=example.com",
	}
	env, err := ApplyEnv(base, settings.ProxySettings{Mode: settings.ProxyModeNone}, nil)
	if err != nil {
		t.Fatalf("ApplyEnv() error = %v", err)
	}
	for _, key := range proxyEnvKeys {
		if value, ok := envLookup(env, key); ok {
			t.Errorf("%s = %q, want removed", key, value)
		}
	}
	if value, _ := envLookup(env, "PATH"); value != "/bin" {
		t.Errorf("PATH = %q, want /bin", value)
	}
	if value, _ := envLookup(env, "KEEP"); value != "1" {
		t.Errorf("KEEP = %q, want 1", value)
	}
}

func TestApplyEnvCustomOverridesPluginEnv(t *testing.T) {
	cfg := settings.ProxySettings{
		Mode:     settings.ProxyModeCustom,
		Protocol: settings.ProxyProtocolHTTP,
		Host:     "127.0.0.1",
		Port:     7890,
		Username: "user",
		Password: "secret",
	}
	pluginEnv := map[string]string{
		"PATH":       "/plugin",
		"HTTP_PROXY": "http://plugin:1",
		"CUSTOM_VAR": "1",
	}
	env, err := ApplyEnv([]string{"PATH=/base"}, cfg, pluginEnv)
	if err != nil {
		t.Fatalf("ApplyEnv() error = %v", err)
	}
	want := "http://user:secret@127.0.0.1:7890"
	for _, key := range []string{"HTTP_PROXY", "HTTPS_PROXY", "ALL_PROXY", "http_proxy", "https_proxy", "all_proxy"} {
		if value, ok := envLookup(env, key); !ok || value != want {
			t.Errorf("%s = %q (present %v), want %q", key, value, ok, want)
		}
	}
	if value, _ := envLookup(env, "PATH"); value != "/plugin" {
		t.Errorf("PATH = %q, want the plugin value to win over the inherited one", value)
	}
	if value, _ := envLookup(env, "CUSTOM_VAR"); value != "1" {
		t.Errorf("CUSTOM_VAR = %q, want 1", value)
	}
	noProxy, _ := envLookup(env, "NO_PROXY")
	if !strings.Contains(noProxy, "localhost") {
		t.Errorf("NO_PROXY = %q, want the default bypass list", noProxy)
	}
}

func TestApplyEnvWithoutProxyKeepsPluginEnv(t *testing.T) {
	pluginEnv := map[string]string{"FOO": "bar", "ALL_PROXY": "socks5://plugin:1"}
	env, err := ApplyEnv([]string{"PATH=/base"}, settings.ProxySettings{Mode: settings.ProxyModeNone}, pluginEnv)
	if err != nil {
		t.Fatalf("ApplyEnv() error = %v", err)
	}
	if value, _ := envLookup(env, "FOO"); value != "bar" {
		t.Errorf("FOO = %q, want bar", value)
	}
	if value, ok := envLookup(env, "ALL_PROXY"); ok {
		t.Errorf("ALL_PROXY = %q, want removed even when the plugin declares it", value)
	}
}

func TestResolveFromEnv(t *testing.T) {
	restore := getenv
	t.Cleanup(func() { getenv = restore })

	values := map[string]string{
		"HTTP_PROXY":  "http://127.0.0.1:8080",
		"HTTPS_PROXY": "http://127.0.0.1:8443",
		"ALL_PROXY":   "socks5://127.0.0.1:1080",
		"NO_PROXY":    "localhost, .corp.example",
	}
	getenv = func(key string) string { return values[key] }

	system := resolveFromEnv()
	if system.HTTP == nil || system.HTTP.String() != values["HTTP_PROXY"] {
		t.Errorf("HTTP = %v, want %s", system.HTTP, values["HTTP_PROXY"])
	}
	if system.HTTPS == nil || system.HTTPS.String() != values["HTTPS_PROXY"] {
		t.Errorf("HTTPS = %v, want %s", system.HTTPS, values["HTTPS_PROXY"])
	}
	if system.SOCKS == nil || system.SOCKS.String() != values["ALL_PROXY"] {
		t.Errorf("SOCKS = %v, want %s", system.SOCKS, values["ALL_PROXY"])
	}
	if len(system.Bypass) != 2 || system.Bypass[1] != ".corp.example" {
		t.Errorf("Bypass = %v, want two entries with trimmed values", system.Bypass)
	}
}

func TestIsLocalHost(t *testing.T) {
	for _, host := range []string{"localhost", "api.localhost", "127.0.0.1", "::1", "[::1]"} {
		if !isLocalHost(host) {
			t.Errorf("isLocalHost(%q) = false, want true", host)
		}
	}
	for _, host := range []string{"github.com", "10.0.0.1", "example.local"} {
		if isLocalHost(host) {
			t.Errorf("isLocalHost(%q) = true, want false", host)
		}
	}
}
