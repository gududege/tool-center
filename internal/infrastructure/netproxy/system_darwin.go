//go:build darwin

package netproxy

import (
	"os/exec"
	"strconv"
	"strings"
)

// ResolveSystem asks scutil for the system proxy settings, which avoids cgo and the System
// Configuration framework.
func ResolveSystem() (SystemProxy, error) {
	output, err := exec.Command("scutil", "--proxy").Output()
	if err != nil {
		return SystemProxy{}, err
	}
	return parseScutilProxy(string(output)), nil
}

// parseScutilProxy parses the text output of "scutil --proxy", for example:
//
//	<dictionary> {
//	  ExceptionsList : <array> {
//	    0 : *.local
//	  }
//	  HTTPEnable : 1
//	  HTTPPort : 7890
//	  HTTPProxy : 127.0.0.1
//	}
func parseScutilProxy(text string) SystemProxy {
	var system SystemProxy
	var httpHost, httpsHost, socksHost string
	var httpPort, httpsPort, socksPort int
	var httpOn, httpsOn, socksOn, pacOn int
	pacURL := ""
	inExceptions := false

	for _, raw := range strings.Split(text, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		if inExceptions {
			if line == "}" {
				inExceptions = false
				continue
			}
			if _, value, ok := strings.Cut(line, " : "); ok {
				system.Bypass = append(system.Bypass, strings.TrimSpace(value))
			}
			continue
		}

		key, value, ok := strings.Cut(line, " : ")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		switch key {
		case "ExceptionsList":
			inExceptions = strings.HasPrefix(value, "<array>")
		case "HTTPEnable":
			httpOn, _ = strconv.Atoi(value)
		case "HTTPSEnable":
			httpsOn, _ = strconv.Atoi(value)
		case "SOCKSEnable":
			socksOn, _ = strconv.Atoi(value)
		case "HTTPProxy":
			httpHost = value
		case "HTTPSProxy":
			httpsHost = value
		case "SOCKSProxy":
			socksHost = value
		case "HTTPPort":
			httpPort, _ = strconv.Atoi(value)
		case "HTTPSPort":
			httpsPort, _ = strconv.Atoi(value)
		case "SOCKSPort":
			socksPort, _ = strconv.Atoi(value)
		case "ProxyAutoConfigEnable":
			pacOn, _ = strconv.Atoi(value)
		case "ProxyAutoConfigURLString":
			pacURL = value
		}
	}

	if httpOn == 1 {
		system.HTTP = proxyURLFor("http", hostPort(httpHost, httpPort))
	}
	if httpsOn == 1 {
		system.HTTPS = proxyURLFor("http", hostPort(httpsHost, httpsPort))
	}
	if socksOn == 1 {
		system.SOCKS = proxyURLFor("socks5", hostPort(socksHost, socksPort))
	}
	if system.Empty() {
		system.PACOnly = pacOn == 1 && pacURL != ""
	}
	return system
}
