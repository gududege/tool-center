package netproxy

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gududege/tool-center/internal/domain/settings"
)

func TestProbeGitHubPrefixesReportsEveryPrefix(t *testing.T) {
	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "nope", http.StatusBadGateway)
	}))
	defer bad.Close()
	good := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// The probe appends the target URL to the prefix, so the path starts with the GitHub URL.
		if got := r.URL.Path; got != "/"+ProbeTarget {
			t.Errorf("probe path = %q, want %q", got, "/"+ProbeTarget)
		}
		_, _ = w.Write([]byte("hello"))
	}))
	defer good.Close()

	cfg := settings.RegistryProxySettings{
		Mode:           settings.ProxyModeGitHub,
		GitHubPrefixes: []string{bad.URL, good.URL},
	}
	results := ProbeGitHubPrefixes(cfg)

	if len(results) != 2 {
		t.Fatalf("got %d results, want 2", len(results))
	}
	if results[0].Prefix != bad.URL+"/" {
		t.Errorf("first prefix = %q, want %q", results[0].Prefix, bad.URL+"/")
	}
	if results[0].OK || results[0].Status != http.StatusBadGateway || results[0].Err == nil {
		t.Errorf("first result = %+v, want a 502 failure", results[0])
	}
	// The failing prefix must not stop the remaining probes.
	if !results[1].OK || results[1].Status != http.StatusOK || results[1].Err != nil {
		t.Errorf("second result = %+v, want success", results[1])
	}
	if results[1].Latency <= 0 {
		t.Errorf("latency = %v, want a positive duration", results[1].Latency)
	}
}

func TestProbeGitHubPrefixesRejectsInvalidPrefix(t *testing.T) {
	cfg := settings.RegistryProxySettings{
		Mode:           settings.ProxyModeGitHub,
		GitHubPrefixes: []string{"not-a-url"},
	}
	results := ProbeGitHubPrefixes(cfg)
	if len(results) != 1 {
		t.Fatalf("got %d results, want 1", len(results))
	}
	if results[0].OK || results[0].Err == nil {
		t.Errorf("result = %+v, want a failure", results[0])
	}
}

func TestProbeGitHubPrefixesTimesOut(t *testing.T) {
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(200 * time.Millisecond)
		_, _ = w.Write([]byte("late"))
	}))
	defer slow.Close()

	restore := probeTimeout
	probeTimeout = 30 * time.Millisecond
	t.Cleanup(func() { probeTimeout = restore })

	results := ProbeGitHubPrefixes(settings.RegistryProxySettings{
		Mode:           settings.ProxyModeGitHub,
		GitHubPrefixes: []string{slow.URL},
	})
	if len(results) != 1 {
		t.Fatalf("got %d results, want 1", len(results))
	}
	if results[0].OK || results[0].Err == nil {
		t.Errorf("result = %+v, want a timeout failure", results[0])
	}
}
