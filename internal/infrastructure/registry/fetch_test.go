package registry

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gududege/tool-center/internal/domain/settings"
	"github.com/gududege/tool-center/internal/infrastructure/netproxy"
)

const githubAddress = "https://raw.githubusercontent.com/owner/repo/main/registry.json"

func TestReadRemoteWithFallbackTriesEveryPrefix(t *testing.T) {
	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "boom", http.StatusInternalServerError)
	}))
	defer bad.Close()
	good := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer good.Close()

	cfg := settings.RegistryProxySettings{
		Mode:           settings.ProxyModeGitHub,
		GitHubPrefixes: []string{bad.URL + "/", good.URL + "/"},
	}.Normalized()
	client, err := netproxy.RegistryClient(cfg)
	if err != nil {
		t.Fatalf("RegistryClient() error = %v", err)
	}

	data, err := readRemoteWithFallback(client, githubAddress, cfg, 1024)
	if err != nil {
		t.Fatalf("readRemoteWithFallback() error = %v", err)
	}
	if string(data) != `{"ok":true}` {
		t.Fatalf("body = %q, want the second prefix's response", data)
	}
}

func TestReadRemoteWithFallbackAggregatesErrors(t *testing.T) {
	first := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "first", http.StatusBadGateway)
	}))
	defer first.Close()
	second := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "second", http.StatusNotFound)
	}))
	defer second.Close()

	cfg := settings.RegistryProxySettings{
		Mode:           settings.ProxyModeGitHub,
		GitHubPrefixes: []string{first.URL + "/", second.URL + "/"},
	}.Normalized()
	client, err := netproxy.RegistryClient(cfg)
	if err != nil {
		t.Fatalf("RegistryClient() error = %v", err)
	}

	_, err = readRemoteWithFallback(client, githubAddress, cfg, 1024)
	if err == nil {
		t.Fatal("expected an error when every prefix fails")
	}
	message := err.Error()
	if !strings.Contains(message, "all GitHub proxies failed") {
		t.Errorf("error %q does not mention the aggregated failure", message)
	}
	if !strings.Contains(message, "502 Bad Gateway") || !strings.Contains(message, "404 Not Found") {
		t.Errorf("error %q does not include both attempts", message)
	}
}

func TestReadRemoteWithFallbackSingleCandidate(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "nope", http.StatusForbidden)
	}))
	defer server.Close()

	cfg := settings.RegistryProxySettings{Mode: settings.ProxyModeNone}
	client, err := netproxy.RegistryClient(cfg)
	if err != nil {
		t.Fatalf("RegistryClient() error = %v", err)
	}
	_, err = readRemoteWithFallback(client, server.URL+"/registry.json", cfg, 1024)
	if err == nil || !strings.Contains(err.Error(), "403") {
		t.Fatalf("error = %v, want the HTTP status", err)
	}
}
