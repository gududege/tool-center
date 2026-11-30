//go:build linux

package netproxy

// ResolveSystem reads the conventional proxy environment variables on Linux: desktop environments
// export them for applications that do not speak a system proxy API.
func ResolveSystem() (SystemProxy, error) {
	return resolveFromEnv(), nil
}
