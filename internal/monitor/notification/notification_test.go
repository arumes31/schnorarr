package notification

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestValidateDiscordWebhook(t *testing.T) {
	valid := []string{
		"",
		"https://discord.com/api/webhooks/123/abc",
		"https://discordapp.com/api/webhooks/123/abc",
	}
	for _, u := range valid {
		if err := ValidateDiscordWebhook(u); err != nil {
			t.Errorf("%q rejected: %v", u, err)
		}
	}
	invalid := []string{
		"http://discord.com/api/webhooks/123/abc",
		"https://169.254.169.254/latest/meta-data",
		"https://discord.com.evil.example/api/webhooks/1/a",
		"https://discord.com:8443/api/webhooks/1/a",
		"https://user@discord.com/api/webhooks/1/a",
		"https://discord.com/other",
		"not a url",
	}
	for _, u := range invalid {
		if err := ValidateDiscordWebhook(u); err == nil {
			t.Errorf("%q accepted", u)
		}
	}
}

func TestClientDoesNotFollowRedirects(t *testing.T) {
	if httpClient.CheckRedirect == nil || httpClient.Timeout == 0 {
		t.Fatal("notification client must have a timeout and refuse redirects")
	}
}

func TestSendErrorsDoNotLeakSecrets(t *testing.T) {
	// Port 0 fails to connect immediately, producing a transport error that
	// would otherwise embed the full webhook URL.
	d := &Discord{WebhookURL: "https://127.0.0.1:0/api/webhooks/1/SECRETTOKEN"}
	err := d.Send("m", "INFO")
	if err == nil || strings.Contains(err.Error(), "SECRETTOKEN") {
		t.Errorf("error leaks secret or is nil: %v", err)
	}
}

func TestMalformedRedirectDoesNotLeakSecrets(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Location", "/api/webhooks/1/SECRETTOKEN%ZZ")
		w.WriteHeader(http.StatusFound)
	}))
	defer srv.Close()
	d := &Discord{WebhookURL: srv.URL + "/api/webhooks/1/SECRETTOKEN"}
	if err := d.Send("m", "INFO"); err == nil || strings.Contains(err.Error(), "SECRETTOKEN") {
		t.Errorf("error leaks secret or is nil: %v", err)
	}
}
