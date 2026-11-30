package settings

import "testing"

func TestNormalizeGitHubPrefixes(t *testing.T) {
	got := NormalizeGitHubPrefixes([]string{
		" https://a.example ",
		"https://b.example/",
		"https://a.example",
		"",
	})
	want := []string{"https://a.example/", "https://b.example/"}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("prefix %d = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestProxySettingsNormalized(t *testing.T) {
	got := ProxySettings{Mode: " CUSTOM ", Protocol: "SOCKS5", Host: " 127.0.0.1 "}.Normalized()
	if got.Mode != ProxyModeCustom {
		t.Errorf("Mode = %q, want custom", got.Mode)
	}
	if got.Protocol != ProxyProtocolSOCKS5 {
		t.Errorf("Protocol = %q, want socks5", got.Protocol)
	}
	if got.Host != "127.0.0.1" {
		t.Errorf("Host = %q, want trimmed host", got.Host)
	}
	if got.Port != DefaultProxyPort {
		t.Errorf("Port = %d, want %d", got.Port, DefaultProxyPort)
	}

	fallback := ProxySettings{Mode: "something-else", Protocol: "ftp"}.Normalized()
	if fallback.Mode != ProxyModeNone {
		t.Errorf("unknown mode = %q, want none", fallback.Mode)
	}
	if fallback.Protocol != ProxyProtocolHTTP {
		t.Errorf("unknown protocol = %q, want http", fallback.Protocol)
	}
}

func TestProxySettingsValidate(t *testing.T) {
	cases := []struct {
		name    string
		proxy   ProxySettings
		wantErr bool
	}{
		{"none ignores empty fields", ProxySettings{Mode: ProxyModeNone}, false},
		{"custom without host", ProxySettings{Mode: ProxyModeCustom, Protocol: ProxyProtocolHTTP, Port: 8080}, true},
		{"custom with scheme in host", ProxySettings{Mode: ProxyModeCustom, Protocol: ProxyProtocolHTTP, Host: "http://127.0.0.1", Port: 8080}, true},
		{"custom port out of range", ProxySettings{Mode: ProxyModeCustom, Protocol: ProxyProtocolHTTP, Host: "127.0.0.1", Port: 70000}, true},
		{"valid custom", ProxySettings{Mode: ProxyModeCustom, Protocol: ProxyProtocolSOCKS5, Host: "127.0.0.1", Port: 1080}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.proxy.Validate(); (err != nil) != tc.wantErr {
				t.Fatalf("Validate() error = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}

func TestRegistryProxySettingsValidate(t *testing.T) {
	empty := RegistryProxySettings{Mode: ProxyModeGitHub, GitHubPrefixes: []string{}}
	if err := empty.Validate(); err == nil {
		t.Error("expected an error for an empty GitHub prefix list")
	}

	invalid := RegistryProxySettings{Mode: ProxyModeGitHub, GitHubPrefixes: []string{"gh-proxy.com"}}
	if err := invalid.Validate(); err == nil {
		t.Error("expected an error for a prefix without a scheme")
	}

	valid := RegistryProxySettings{
		Mode:           ProxyModeGitHub,
		GitHubPrefixes: []string{"https://gh-proxy.com/", "https://ghfast.top/"},
	}
	if err := valid.Validate(); err != nil {
		t.Errorf("Validate() = %v, want nil", err)
	}
}

func TestProxySettingsURL(t *testing.T) {
	proxy := ProxySettings{
		Mode:     ProxyModeCustom,
		Protocol: ProxyProtocolHTTP,
		Host:     "127.0.0.1",
		Port:     8080,
		Username: "user",
		Password: "secret",
	}
	if got, want := proxy.URL(), "http://user:secret@127.0.0.1:8080"; got != want {
		t.Errorf("URL() = %q, want %q", got, want)
	}

	withoutAuth := ProxySettings{Protocol: ProxyProtocolSOCKS5, Host: "::1", Port: 1080}
	if got, want := withoutAuth.URL(), "socks5://[::1]:1080"; got != want {
		t.Errorf("URL() = %q, want %q", got, want)
	}
}
