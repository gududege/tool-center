package netproxy

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/gududege/tool-center/internal/domain/settings"
)

// ProbeTimeout bounds one connectivity test. It is shorter than AttemptTimeout on purpose: the test
// is interactive, and a mirror that needs longer than this is reported as unreachable.
const ProbeTimeout = 10 * time.Second

// probeTimeout is a variable so tests can shorten it.
var probeTimeout = ProbeTimeout

// ProbeTarget is a tiny, permanently available file on a GitHub host. Mirror prefixes rewrite
// GitHub URLs, so probing it exercises the same path a registry or plugin download would use.
const ProbeTarget = "https://raw.githubusercontent.com/octocat/Hello-World/master/README"

// ProbeResult is the outcome of testing one mirror prefix.
type ProbeResult struct {
	// Prefix is the normalized prefix that was tested (trailing slash included).
	Prefix string
	// OK is true only for a 2xx response whose body could be read completely.
	OK bool
	// Status is the HTTP status code, or 0 when the request never completed.
	Status int
	// Latency is the time until the response headers arrived (time to first byte).
	Latency time.Duration
	// Err explains a failure; nil when OK.
	Err error
}

// ProbeGitHubPrefixes tests every configured prefix sequentially and reports the latency of each.
//
// Unlike CandidateURLs/readRemoteWithFallback, every prefix is tested: the caller wants a table of
// results, not the first working mirror. The transport matches GitHub mode, which connects directly
// to the mirror host (mirrors are themselves the proxy), so the reported latency is what a fetch
// would see.
func ProbeGitHubPrefixes(cfg settings.RegistryProxySettings) []ProbeResult {
	cfg = cfg.Normalized()
	cfg.Mode = settings.ProxyModeGitHub
	client, clientErr := RegistryClient(cfg)

	results := make([]ProbeResult, 0, len(cfg.GitHubPrefixes))
	for _, prefix := range cfg.GitHubPrefixes {
		results = append(results, probePrefix(client, clientErr, prefix))
	}
	return results
}

func probePrefix(client *http.Client, clientErr error, prefix string) ProbeResult {
	result := ProbeResult{Prefix: prefix}
	if clientErr != nil {
		result.Err = clientErr
		return result
	}
	parsed, err := url.Parse(prefix)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		result.Err = fmt.Errorf("invalid prefix: use an absolute http(s) URL")
		return result
	}

	ctx, cancel := context.WithTimeout(context.Background(), probeTimeout)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, prefix+ProbeTarget, nil)
	if err != nil {
		result.Err = err
		return result
	}

	start := time.Now()
	response, err := client.Do(request)
	result.Latency = time.Since(start)
	if err != nil {
		result.Err = err
		return result
	}
	defer response.Body.Close()
	result.Status = response.StatusCode
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		result.Err = fmt.Errorf("HTTP %s", response.Status)
		return result
	}

	// Read the body (it is tiny): a mirror that returns headers and then breaks the stream is not
	// usable for a download either.
	if _, err := io.Copy(io.Discard, io.LimitReader(response.Body, 4<<10)); err != nil {
		result.Err = fmt.Errorf("read response: %w", err)
		return result
	}
	result.OK = true
	return result
}
