package settings

import (
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"
)

// Proxy modes. Both proxy surfaces share "none", "system" and "custom"; "github" only exists for
// registry fetching, where GitHub URLs are rewritten through a list of mirror prefixes.
const (
	ProxyModeNone   = "none"
	ProxyModeSystem = "system"
	ProxyModeCustom = "custom"
	ProxyModeGitHub = "github"
)

// Supported custom proxy protocols. http and https mean an HTTP proxy (the scheme describes the
// connection to the proxy); socks5 is a SOCKS5 proxy.
const (
	ProxyProtocolHTTP   = "http"
	ProxyProtocolHTTPS  = "https"
	ProxyProtocolSOCKS5 = "socks5"
)

// DefaultProxyPort is used for a custom proxy when the port is left unset.
const DefaultProxyPort = 8080

// ProxySettings configures the proxy environment injected into plugin processes.
type ProxySettings struct {
	// Mode is none, system or custom.
	Mode string
	// Protocol, Host, Port, Username and Password are only used in custom mode; they are kept when
	// another mode is selected so switching back does not lose the configuration.
	Protocol string
	Host     string
	Port     int
	Username string
	Password string
}

// RegistryProxySettings configures how registries and plugin binaries are downloaded.
type RegistryProxySettings struct {
	// Mode is none, github, system or custom.
	Mode string
	// GitHubPrefixes are tried in order for GitHub-hosted URLs, for example
	// "https://gh-proxy.com/" followed by the original URL.
	GitHubPrefixes []string
	// Custom-mode fields, shared with ProxySettings.
	Protocol string
	Host     string
	Port     int
	Username string
	Password string
}

// DefaultGitHubPrefixes returns the built-in GitHub mirror prefixes in their default try order.
func DefaultGitHubPrefixes() []string {
	return []string{
		"https://gh-proxy.com/",
		"https://ghfast.top/",
		"https://fastgit.cc/",
	}
}

// Normalized returns the proxy settings with a valid mode, protocol and port. The custom fields are
// preserved in every mode.
func (p ProxySettings) Normalized() ProxySettings {
	out := p
	out.Mode = normalizeMode(out.Mode, ProxyModeNone, ProxyModeSystem, ProxyModeCustom)
	out.Protocol = normalizeProtocol(out.Protocol)
	out.Host = strings.TrimSpace(out.Host)
	out.Username = strings.TrimSpace(out.Username)
	if out.Port == 0 {
		out.Port = DefaultProxyPort
	}
	return out
}

// Normalized returns the registry proxy settings with a valid mode and normalized prefix list.
// A nil prefix list falls back to the defaults; an explicitly empty list is kept so validation can
// reject it (the UI never saves an empty GitHub list).
func (r RegistryProxySettings) Normalized() RegistryProxySettings {
	out := r
	out.Mode = normalizeMode(out.Mode, ProxyModeNone, ProxyModeGitHub, ProxyModeSystem, ProxyModeCustom)
	if out.GitHubPrefixes == nil {
		out.GitHubPrefixes = DefaultGitHubPrefixes()
	} else {
		out.GitHubPrefixes = NormalizeGitHubPrefixes(out.GitHubPrefixes)
	}
	out.Protocol = normalizeProtocol(out.Protocol)
	out.Host = strings.TrimSpace(out.Host)
	out.Username = strings.TrimSpace(out.Username)
	if out.Port == 0 {
		out.Port = DefaultProxyPort
	}
	return out
}

// NormalizeGitHubPrefixes trims entries, adds the trailing slash required for concatenation and
// removes duplicates while keeping the user's order.
func NormalizeGitHubPrefixes(prefixes []string) []string {
	out := make([]string, 0, len(prefixes))
	seen := make(map[string]bool, len(prefixes))
	for _, prefix := range prefixes {
		prefix = strings.TrimSpace(prefix)
		if prefix == "" {
			continue
		}
		if !strings.HasSuffix(prefix, "/") {
			prefix += "/"
		}
		if seen[prefix] {
			continue
		}
		seen[prefix] = true
		out = append(out, prefix)
	}
	return out
}

// Validate rejects a custom proxy that cannot be turned into a URL, and a GitHub mode without any
// prefix. Other modes never need validation.
func (p ProxySettings) Validate() error {
	normalized := p.Normalized()
	if normalized.Mode != ProxyModeCustom {
		return nil
	}
	return validateCustomProxy(normalized.Protocol, normalized.Host, normalized.Port)
}

// Validate rejects an invalid registry proxy configuration.
func (r RegistryProxySettings) Validate() error {
	normalized := r.Normalized()
	switch normalized.Mode {
	case ProxyModeCustom:
		return validateCustomProxy(normalized.Protocol, normalized.Host, normalized.Port)
	case ProxyModeGitHub:
		if len(normalized.GitHubPrefixes) == 0 {
			return fmt.Errorf("at least one GitHub proxy prefix is required")
		}
		for _, prefix := range normalized.GitHubPrefixes {
			parsed, err := url.Parse(prefix)
			if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
				return fmt.Errorf("invalid GitHub proxy prefix %q: use an absolute http(s) URL", prefix)
			}
		}
	}
	return nil
}

// URL turns the custom proxy settings into an absolute proxy URL, including the credentials when a
// username is configured.
func (p ProxySettings) URL() string {
	return buildProxyURL(p.Protocol, p.Host, p.Port, p.Username, p.Password)
}

// CustomProxy returns the custom-mode half of the registry proxy settings as a ProxySettings.
func (r RegistryProxySettings) CustomProxy() ProxySettings {
	return ProxySettings{
		Mode:     ProxyModeCustom,
		Protocol: r.Protocol,
		Host:     r.Host,
		Port:     r.Port,
		Username: r.Username,
		Password: r.Password,
	}
}

func validateCustomProxy(protocol, host string, port int) error {
	if strings.Contains(host, "://") {
		return fmt.Errorf("proxy host must not include a scheme")
	}
	if host == "" {
		return fmt.Errorf("proxy host is required")
	}
	if port < 1 || port > 65535 {
		return fmt.Errorf("proxy port must be between 1 and 65535")
	}
	switch protocol {
	case ProxyProtocolHTTP, ProxyProtocolHTTPS, ProxyProtocolSOCKS5:
	default:
		return fmt.Errorf("unsupported proxy protocol %q", protocol)
	}
	return nil
}

func buildProxyURL(protocol, host string, port int, username, password string) string {
	u := &url.URL{
		Scheme: protocol,
		Host:   net.JoinHostPort(strings.Trim(host, "[]"), strconv.Itoa(port)),
	}
	if username != "" {
		u.User = url.UserPassword(username, password)
	}
	return u.String()
}

func normalizeMode(value string, allowed ...string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	for _, mode := range allowed {
		if value == mode {
			return value
		}
	}
	return ProxyModeNone
}

func normalizeProtocol(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case ProxyProtocolHTTPS:
		return ProxyProtocolHTTPS
	case ProxyProtocolSOCKS5:
		return ProxyProtocolSOCKS5
	default:
		return ProxyProtocolHTTP
	}
}
