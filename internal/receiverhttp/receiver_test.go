package receiverhttp

import (
	"net/http"
	"net/url"
	"testing"
)

func TestReceiverHTTPSByDefault(t *testing.T) {
	t.Setenv("ENGINE_API_HTTP_OVER_TUNNEL", "")
	t.Setenv("ENGINE_API_PORT", "")
	for _, path := range []string{"/api/manifest", "/api/stat", "/api/delete", "/api/storage-ready", "/health"} {
		raw, err := Endpoint("receiver.example", path, url.Values{"path": {"folder name"}})
		if err != nil {
			t.Fatal(err)
		}
		u, err := url.Parse(raw)
		if err != nil || u.Scheme != "https" || u.Host != "receiver.example:443" || u.Path != path || u.Query().Get("path") != "folder name" {
			t.Fatalf("unexpected receiver URL %q (%v)", raw, err)
		}
	}
	client := Client(0)
	if client.Transport.(*http.Transport).Proxy != nil || client.CheckRedirect(nil, nil) != http.ErrUseLastResponse {
		t.Fatal("receiver client must not use a proxy or follow redirects")
	}
}

func TestReceiverExplicitTunnelAndPort(t *testing.T) {
	t.Setenv("ENGINE_API_HTTP_OVER_TUNNEL", "true")
	t.Setenv("ENGINE_API_PORT", "")
	got, err := Endpoint("receiver", "/health", nil)
	if err != nil || got != "http://receiver:8080/health" {
		t.Fatalf("tunnel endpoint = %q, %v", got, err)
	}
	t.Setenv("ENGINE_API_HTTP_OVER_TUNNEL", "false")
	t.Setenv("ENGINE_API_PORT", "9443")
	got, err = Endpoint("2001:db8::1", "/health", nil)
	if err != nil || got != "https://[2001:db8::1]:9443/health" {
		t.Fatalf("custom TLS endpoint = %q, %v", got, err)
	}
}

func TestReceiverRejectsInvalidConfiguration(t *testing.T) {
	t.Setenv("ENGINE_API_HTTP_OVER_TUNNEL", "invalid")
	t.Setenv("ENGINE_API_PORT", "")
	if _, err := Endpoint("receiver", "/health", nil); err == nil {
		t.Fatal("invalid tunnel choice accepted")
	}
	t.Setenv("ENGINE_API_HTTP_OVER_TUNNEL", "false")
	t.Setenv("ENGINE_API_PORT", "65536")
	if _, err := Endpoint("receiver", "/health", nil); err == nil {
		t.Fatal("invalid port accepted")
	}
	t.Setenv("ENGINE_API_PORT", "")
	if _, err := Endpoint("https://receiver", "/health", nil); err == nil {
		t.Fatal("expected a hostname, not a URL")
	}
}
