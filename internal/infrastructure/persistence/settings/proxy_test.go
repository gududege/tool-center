package settings

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	domainSettings "github.com/gududege/tool-center/internal/domain/settings"
)

func TestRepositorySealsProxyPasswords(t *testing.T) {
	tmpFile := filepath.Join(t.TempDir(), "settings.json")
	repo := NewRepository(tmpFile)

	s := domainSettings.DefaultSettings()
	s.Proxy = domainSettings.ProxySettings{
		Mode:     domainSettings.ProxyModeCustom,
		Protocol: domainSettings.ProxyProtocolHTTP,
		Host:     "127.0.0.1",
		Port:     8080,
		Username: "user",
		Password: "proxy-secret",
	}
	s.RegistryProxy = domainSettings.RegistryProxySettings{
		Mode:     domainSettings.ProxyModeCustom,
		Protocol: domainSettings.ProxyProtocolSOCKS5,
		Host:     "127.0.0.1",
		Port:     1080,
		Password: "registry-secret",
	}
	if err := repo.Save(s); err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	raw, err := os.ReadFile(tmpFile)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if strings.Contains(string(raw), "proxy-secret") || strings.Contains(string(raw), "registry-secret") {
		t.Fatalf("settings.json contains a plain-text password:\n%s", raw)
	}
	if !strings.Contains(string(raw), "enc:v1:") {
		t.Fatalf("settings.json does not contain an obfuscated value:\n%s", raw)
	}

	stored, err := repo.Get()
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if stored.Proxy.Password != "proxy-secret" {
		t.Errorf("in-memory proxy password = %q, want the plain text", stored.Proxy.Password)
	}
	if stored.RegistryProxy.Password != "registry-secret" {
		t.Errorf("in-memory registry proxy password = %q, want the plain text", stored.RegistryProxy.Password)
	}

	reloaded := NewRepository(tmpFile)
	if err := reloaded.Load(); err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	got, err := reloaded.Get()
	if err != nil {
		t.Fatalf("Get() after reload error = %v", err)
	}
	if got.Proxy.Password != "proxy-secret" || got.RegistryProxy.Password != "registry-secret" {
		t.Errorf("passwords after reload = %q / %q, want the plain text", got.Proxy.Password, got.RegistryProxy.Password)
	}
}

func TestRepositoryLegacySettingsGetProxyDefaults(t *testing.T) {
	tmpFile := filepath.Join(t.TempDir(), "settings.json")
	legacy := `{"Theme":"light","Proxy":{"Mode":"custom","Host":"10.0.0.1","Port":3128,"Password":"legacy-plain"}}`
	if err := os.WriteFile(tmpFile, []byte(legacy), 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	repo := NewRepository(tmpFile)
	if err := repo.Load(); err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	s, err := repo.Get()
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}

	if s.Theme != "light" {
		t.Errorf("Theme = %q, want light", s.Theme)
	}
	if s.Proxy.Password != "legacy-plain" {
		t.Errorf("Proxy.Password = %q, want the legacy plain text", s.Proxy.Password)
	}
	if s.Proxy.Protocol != domainSettings.ProxyProtocolHTTP {
		t.Errorf("Proxy.Protocol = %q, want the default protocol", s.Proxy.Protocol)
	}
	if s.RegistryProxy.Mode != domainSettings.ProxyModeNone {
		t.Errorf("RegistryProxy.Mode = %q, want none", s.RegistryProxy.Mode)
	}
	if len(s.RegistryProxy.GitHubPrefixes) != len(domainSettings.DefaultGitHubPrefixes()) {
		t.Errorf("RegistryProxy.GitHubPrefixes = %v, want the defaults", s.RegistryProxy.GitHubPrefixes)
	}
	if s.RegistryProxy.Port != domainSettings.DefaultProxyPort {
		t.Errorf("RegistryProxy.Port = %d, want %d", s.RegistryProxy.Port, domainSettings.DefaultProxyPort)
	}
}
