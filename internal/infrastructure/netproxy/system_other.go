//go:build !windows && !darwin && !linux

package netproxy

// ResolveSystem falls back to the proxy environment variables on platforms without an OS resolver.
func ResolveSystem() (SystemProxy, error) {
	return resolveFromEnv(), nil
}
