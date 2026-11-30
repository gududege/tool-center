//go:build windows

package netproxy

import (
	"strings"

	"golang.org/x/sys/windows/registry"
)

const internetSettingsKey = `Software\Microsoft\Windows\CurrentVersion\Internet Settings`

// ResolveSystem reads the current user's Internet Settings. Only an explicit ProxyServer is
// supported: PAC (AutoConfigURL) needs a script engine, so a PAC-only configuration is reported as
// PACOnly and the caller connects directly.
func ResolveSystem() (SystemProxy, error) {
	key, err := registry.OpenKey(registry.CURRENT_USER, internetSettingsKey, registry.QUERY_VALUE)
	if err != nil {
		return SystemProxy{}, err
	}
	defer key.Close()

	enabled, _, _ := key.GetIntegerValue("ProxyEnable")
	server, _, _ := key.GetStringValue("ProxyServer")
	override, _, _ := key.GetStringValue("ProxyOverride")
	pacURL, _, _ := key.GetStringValue("AutoConfigURL")

	var system SystemProxy
	system.Bypass = splitBypass(override, ";")
	if enabled == 0 || strings.TrimSpace(server) == "" {
		system.PACOnly = strings.TrimSpace(pacURL) != ""
		return system, nil
	}
	assignProxyServer(&system, server)
	if system.Empty() {
		system.PACOnly = strings.TrimSpace(pacURL) != ""
	}
	return system, nil
}

// assignProxyServer parses the two formats Windows accepts for ProxyServer:
// "host:port" or "http=host:port;https=host:port;socks=host:port".
func assignProxyServer(system *SystemProxy, value string) {
	value = strings.TrimSpace(value)
	if !strings.Contains(value, "=") {
		system.HTTP = proxyURLFor("http", value)
		system.HTTPS = system.HTTP
		return
	}
	for _, part := range strings.Split(value, ";") {
		scheme, address, ok := strings.Cut(part, "=")
		if !ok {
			continue
		}
		scheme = strings.ToLower(strings.TrimSpace(scheme))
		address = strings.TrimSpace(address)
		if address == "" {
			continue
		}
		switch scheme {
		case "http":
			system.HTTP = proxyURLFor("http", address)
		case "https":
			// A per-protocol "https" entry is still a plain HTTP CONNECT proxy for https requests.
			system.HTTPS = proxyURLFor("http", address)
		case "socks", "socks5":
			system.SOCKS = proxyURLFor("socks5", address)
		}
	}
	if system.Empty() {
		system.HTTP = proxyURLFor("http", value)
		system.HTTPS = system.HTTP
	}
}
