// Package netproxy turns the proxy settings into HTTP clients and child-process environment
// variables. It supports explicit direct connections, the operating system's proxy configuration
// and a custom http/https/socks5 proxy, plus the ordered GitHub mirror prefixes used when fetching
// registries and plugins.
package netproxy

import (
	"net"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/gududege/tool-center/internal/domain/settings"
)

// getenv is a variable so tests can substitute the process environment.
var getenv = os.Getenv

// Per-attempt timeouts. A registry pull may try several GitHub prefixes in order, so every attempt
// gets its own short budget instead of one large timeout covering the whole chain.
const (
	// AttemptTimeout is used for registry indexes and manifests.
	AttemptTimeout = 30 * time.Second
	// DownloadAttemptTimeout is used for plugin binary downloads.
	DownloadAttemptTimeout = 60 * time.Second
)

const defaultNoProxy = "localhost,127.0.0.1,::1"

// proxyEnvKeys are the environment variables managed in every mode. Both cases are written because
// curl and some other CLIs read the lower-case variants first.
var proxyEnvKeys = []string{
	"HTTP_PROXY", "HTTPS_PROXY", "ALL_PROXY", "NO_PROXY",
	"http_proxy", "https_proxy", "all_proxy", "no_proxy",
}

// SystemProxy is the proxy configuration resolved from the operating system.
type SystemProxy struct {
	HTTP   *url.URL
	HTTPS  *url.URL
	SOCKS  *url.URL
	Bypass []string
	// PACOnly is true when Windows/macOS only configure an auto-config script: PAC evaluation is not
	// supported, so the caller connects directly.
	PACOnly bool
}

// Any returns the best proxy for a request, preferring the HTTPS entry.
func (s SystemProxy) Any() *url.URL {
	if s.HTTPS != nil {
		return s.HTTPS
	}
	if s.HTTP != nil {
		return s.HTTP
	}
	return s.SOCKS
}

// Empty reports that no explicit proxy is configured.
func (s SystemProxy) Empty() bool {
	return s.HTTP == nil && s.HTTPS == nil && s.SOCKS == nil
}

// RegistryClient builds the HTTP client used for registry and plugin downloads. The client has no
// overall timeout: callers apply AttemptTimeout/DownloadAttemptTimeout per attempt. "none" and
// "github" connect directly and deliberately ignore inherited proxy environment variables.
func RegistryClient(cfg settings.RegistryProxySettings) (*http.Client, error) {
	proxyURL, err := fetchProxyURL(cfg.Normalized())
	if err != nil {
		return nil, err
	}
	return &http.Client{Transport: newTransport(proxyURL)}, nil
}

func fetchProxyURL(cfg settings.RegistryProxySettings) (*url.URL, error) {
	switch cfg.Mode {
	case settings.ProxyModeCustom:
		parsed, err := url.Parse(cfg.CustomProxy().URL())
		if err != nil {
			return nil, err
		}
		return parsed, nil
	case settings.ProxyModeSystem:
		system, err := ResolveSystem()
		if err != nil {
			return nil, err
		}
		return system.Any(), nil
	default:
		return nil, nil
	}
}

// newTransport clones the default transport (keeping its dial/TLS timeouts and HTTP/2 setup) and
// overrides the proxy. A nil proxy means direct: unlike a nil Transport, it never falls back to
// ProxyFromEnvironment.
func newTransport(proxyURL *url.URL) *http.Transport {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	if proxyURL == nil {
		transport.Proxy = nil
		return transport
	}
	transport.Proxy = func(req *http.Request) (*url.URL, error) {
		if isLocalHost(req.URL.Hostname()) {
			return nil, nil
		}
		return proxyURL, nil
	}
	return transport
}

// CandidateURLs returns the URLs to try in order for one remote address. In GitHub mode a
// GitHub-hosted URL is prefixed with every configured mirror; every other address (and every other
// mode) yields the original URL only.
func CandidateURLs(raw string, cfg settings.RegistryProxySettings) []string {
	cfg = cfg.Normalized()
	if cfg.Mode != settings.ProxyModeGitHub {
		return []string{raw}
	}
	parsed, err := url.Parse(raw)
	if err != nil || !isGitHubHost(parsed.Hostname()) {
		return []string{raw}
	}
	if hasAnyPrefix(raw, cfg.GitHubPrefixes) {
		return []string{raw}
	}

	candidates := make([]string, 0, len(cfg.GitHubPrefixes))
	seen := make(map[string]bool, len(cfg.GitHubPrefixes))
	for _, prefix := range cfg.GitHubPrefixes {
		candidate := prefix + raw
		if seen[candidate] {
			continue
		}
		seen[candidate] = true
		candidates = append(candidates, candidate)
	}
	if len(candidates) == 0 {
		return []string{raw}
	}
	return candidates
}

// ApplyEnv merges the inherited process environment with the plugin's declared environment and the
// proxy variables. The proxy wins over a plugin-declared variable of the same name. With mode
// "none" every proxy variable is removed, so the app-level switch always wins over the environment
// it inherited. When the system proxy cannot be resolved the environment is returned without
// proxy variables together with the error, so the caller can report it and still run the task.
func ApplyEnv(base []string, cfg settings.ProxySettings, pluginEnv map[string]string) ([]string, error) {
	values, err := proxyEnvValues(cfg.Normalized())
	return mergeEnv(base, pluginEnv, values, proxyEnvKeys), err
}

func proxyEnvValues(cfg settings.ProxySettings) (map[string]string, error) {
	switch cfg.Mode {
	case settings.ProxyModeCustom:
		value := cfg.URL()
		return proxyValues(value, value, value, defaultNoProxy), nil
	case settings.ProxyModeSystem:
		system, err := ResolveSystem()
		if err != nil {
			return nil, err
		}
		if system.Empty() {
			return nil, nil
		}
		fallback := system.Any().String()
		httpProxy := fallback
		if system.HTTP != nil {
			httpProxy = system.HTTP.String()
		}
		httpsProxy := fallback
		if system.HTTPS != nil {
			httpsProxy = system.HTTPS.String()
		}
		allProxy := fallback
		if system.SOCKS != nil {
			allProxy = system.SOCKS.String()
		}
		return proxyValues(httpProxy, httpsProxy, allProxy, noProxyValue(system.Bypass)), nil
	default:
		return nil, nil
	}
}

func proxyValues(httpProxy, httpsProxy, allProxy, noProxy string) map[string]string {
	return map[string]string{
		"HTTP_PROXY":  httpProxy,
		"http_proxy":  httpProxy,
		"HTTPS_PROXY": httpsProxy,
		"https_proxy": httpsProxy,
		"ALL_PROXY":   allProxy,
		"all_proxy":   allProxy,
		"NO_PROXY":    noProxy,
		"no_proxy":    noProxy,
	}
}

// mergeEnv lays out base, then the plugin environment, then the managed keys: a key present in the
// managed set overrides earlier values, a missing key is deleted.
func mergeEnv(base []string, pluginEnv map[string]string, set map[string]string, managed []string) []string {
	values := make(map[string]string, len(base)+len(pluginEnv)+len(managed))
	order := make([]string, 0, len(base)+len(pluginEnv)+len(managed))
	add := func(key, value string) {
		if _, ok := values[key]; !ok {
			order = append(order, key)
		}
		values[key] = value
	}
	for _, entry := range base {
		key, value, ok := strings.Cut(entry, "=")
		if !ok || key == "" {
			continue
		}
		add(key, value)
	}
	for key, value := range pluginEnv {
		add(key, value)
	}
	for _, key := range managed {
		if value, ok := set[key]; ok {
			add(key, value)
		} else {
			delete(values, key)
		}
	}

	out := make([]string, 0, len(values))
	for _, key := range order {
		if value, ok := values[key]; ok {
			out = append(out, key+"="+value)
		}
	}
	return out
}

func noProxyValue(bypass []string) string {
	if len(bypass) == 0 {
		return defaultNoProxy
	}
	return defaultNoProxy + "," + strings.Join(bypass, ",")
}

func isGitHubHost(host string) bool {
	host = strings.ToLower(host)
	if host == "github.com" || host == "api.github.com" || host == "codeload.github.com" {
		return true
	}
	return strings.HasSuffix(host, ".githubusercontent.com")
}

func hasAnyPrefix(raw string, prefixes []string) bool {
	for _, prefix := range prefixes {
		if prefix != "" && strings.HasPrefix(raw, prefix) {
			return true
		}
	}
	return false
}

func isLocalHost(host string) bool {
	host = strings.ToLower(strings.Trim(host, "[]"))
	if host == "localhost" || strings.HasSuffix(host, ".localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// parseProxyValue accepts "host:port" or an absolute URL and normalizes it into a URL.
func parseProxyValue(raw string) *url.URL {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	if !strings.Contains(raw, "://") {
		raw = "http://" + raw
	}
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Host == "" {
		return nil
	}
	return parsed
}

func splitBypass(value string, separator string) []string {
	parts := strings.Split(value, separator)
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		// "<local>" is a Windows token for "all names without a dot"; it has no NO_PROXY equivalent.
		if part == "" || strings.EqualFold(part, "<local>") {
			continue
		}
		out = append(out, part)
	}
	return out
}

// resolveFromEnv reads the conventional proxy variables. It is used on Linux and as the fallback
// on platforms without an OS proxy API.
func resolveFromEnv() SystemProxy {
	var system SystemProxy
	if value := firstEnv("HTTP_PROXY", "http_proxy"); value != "" {
		system.HTTP = parseProxyValue(value)
	}
	if value := firstEnv("HTTPS_PROXY", "https_proxy"); value != "" {
		system.HTTPS = parseProxyValue(value)
	}
	if value := firstEnv("ALL_PROXY", "all_proxy"); value != "" {
		all := parseProxyValue(value)
		if all != nil {
			if all.Scheme == "socks" || all.Scheme == "socks5" {
				system.SOCKS = all
			} else {
				if system.HTTP == nil {
					system.HTTP = all
				}
				if system.HTTPS == nil {
					system.HTTPS = all
				}
			}
		}
	}
	system.Bypass = splitBypass(firstEnv("NO_PROXY", "no_proxy"), ",")
	return system
}

func firstEnv(keys ...string) string {
	for _, key := range keys {
		if value := strings.TrimSpace(getenv(key)); value != "" {
			return value
		}
	}
	return ""
}

// proxyURLFor builds an absolute proxy URL from a "host:port" value.
func proxyURLFor(scheme, address string) *url.URL {
	if strings.TrimSpace(address) == "" {
		return nil
	}
	parsed, err := url.Parse(scheme + "://" + strings.TrimSpace(address))
	if err != nil || parsed.Host == "" {
		return nil
	}
	return parsed
}

// hostPort joins a host and port, returning "" when either is missing (used by the platform
// resolvers that read host and port from separate fields).
func hostPort(host string, port int) string {
	if host == "" || port <= 0 {
		return ""
	}
	return net.JoinHostPort(strings.Trim(host, "[]"), strconv.Itoa(port))
}
