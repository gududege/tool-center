package registry

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/gududege/tool-center/internal/domain/settings"
	"github.com/gududege/tool-center/internal/infrastructure/netproxy"
)

// proxyProvider returns the live registry proxy settings. It is read for every pull/install so a
// change in Plugins Manager applies to the next request without restarting the app.
type proxyProvider func() (settings.RegistryProxySettings, error)

func currentProxy(provider proxyProvider) (settings.RegistryProxySettings, error) {
	if provider == nil {
		return settings.RegistryProxySettings{Mode: settings.ProxyModeNone}, nil
	}
	cfg, err := provider()
	if err != nil {
		return settings.RegistryProxySettings{}, err
	}
	return cfg.Normalized(), nil
}

// readRemoteWithFallback tries every candidate URL (the original one, or one URL per GitHub mirror
// prefix) and returns the first successful body. Errors are aggregated so the user sees why every
// prefix failed.
func readRemoteWithFallback(client *http.Client, address string, cfg settings.RegistryProxySettings, limit int64) ([]byte, error) {
	candidates := netproxy.CandidateURLs(address, cfg)
	failures := make([]string, 0, len(candidates))
	var lastErr error
	for _, candidate := range candidates {
		data, err := readOnce(client, candidate, limit)
		if err == nil {
			return data, nil
		}
		lastErr = err
		failures = append(failures, fmt.Sprintf("%s: %v", attemptHost(candidate), err))
	}
	if len(candidates) == 1 {
		return nil, lastErr
	}
	return nil, fmt.Errorf("all GitHub proxies failed (%s)", strings.Join(failures, "; "))
}

func readOnce(client *http.Client, address string, limit int64) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), netproxy.AttemptTimeout)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, err
	}
	response, err := client.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s", response.Status)
	}
	data, err := io.ReadAll(io.LimitReader(response.Body, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("larger than %d bytes", limit)
	}
	return data, nil
}

func attemptHost(address string) string {
	parsed, err := url.Parse(address)
	if err != nil || parsed.Host == "" {
		return address
	}
	return parsed.Host
}
