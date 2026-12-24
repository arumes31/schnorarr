package receiverhttp

import (
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

// Endpoint builds a receiver control URL. Plain HTTP is only available as an
// explicit compatibility mode for an authenticated, encrypted private tunnel.
func Endpoint(host, path string, query url.Values) (string, error) {
	httpOverTunnel := false
	if raw := strings.TrimSpace(os.Getenv("ENGINE_API_HTTP_OVER_TUNNEL")); raw != "" {
		var err error
		httpOverTunnel, err = strconv.ParseBool(raw)
		if err != nil {
			return "", fmt.Errorf("ENGINE_API_HTTP_OVER_TUNNEL must be a boolean")
		}
	}
	scheme, port := "https", 443
	if httpOverTunnel {
		scheme, port = "http", 8080
	}
	if raw := strings.TrimSpace(os.Getenv("ENGINE_API_PORT")); raw != "" {
		var err error
		port, err = strconv.Atoi(raw)
		if err != nil || port < 1 || port > 65535 {
			return "", fmt.Errorf("ENGINE_API_PORT must be between 1 and 65535")
		}
	}

	if strings.HasPrefix(host, "[") && strings.HasSuffix(host, "]") {
		host = host[1 : len(host)-1]
	}
	if net.ParseIP(host) == nil {
		if host == "" || strings.ContainsFunc(host, func(r rune) bool {
			switch {
			case 'a' <= r && r <= 'z', 'A' <= r && r <= 'Z', '0' <= r && r <= '9':
				return false
			}
			return r != '-' && r != '.' && r != '_'
		}) {
			return "", fmt.Errorf("invalid receiver hostname; set ENGINE_API_PORT separately")
		}
	}
	u := url.URL{Scheme: scheme, Host: net.JoinHostPort(host, strconv.Itoa(port)), Path: path, RawQuery: query.Encode()}
	return u.String(), nil
}

var transport = func() *http.Transport {
	t := http.DefaultTransport.(*http.Transport).Clone()
	// In tunnel mode a generic HTTP proxy could route outside the tunnel and
	// see credentials. Connect directly to the configured receiver in both modes.
	t.Proxy = nil
	return t
}()

// Client uses normal TLS verification and never follows a redirect with
// credentials or a storage token. It shares a transport for connection reuse.
func Client(timeout time.Duration) *http.Client {
	return &http.Client{
		Transport:     transport,
		Timeout:       timeout,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}
