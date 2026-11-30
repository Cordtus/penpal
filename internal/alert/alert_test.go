package alert

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/cordtus/penpal/internal/settings"
)

func TestTestDeliversToConfiguredNotifiers(t *testing.T) {
	var got string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		got = string(b)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	cfg := settings.Config{}
	cfg.Notifiers.Discord.Webhook = srv.URL

	if err := Test(cfg, srv.Client()); err != nil {
		t.Fatalf("Test returned error for a healthy webhook: %v", err)
	}
	if !strings.Contains(got, "penpal test alert") {
		t.Fatalf("webhook did not receive the test alert, got: %s", got)
	}

	failing := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer failing.Close()
	cfg.Notifiers.Discord.Webhook = failing.URL
	if err := Test(cfg, failing.Client()); err == nil {
		t.Fatal("Test returned nil for a failing webhook")
	}
}

func TestTestNoNotifiersConfigured(t *testing.T) {
	if err := Test(settings.Config{}, http.DefaultClient); err == nil {
		t.Fatal("Test returned nil with no notifiers configured")
	}
}

func TestTestPartialFailure(t *testing.T) {
	cfg := settings.Config{}
	cfg.Notifiers.Discord.Webhook = "http://discord.example/hook"
	cfg.Notifiers.Telegram.Key = "unused"

	// ponytail: fake transport so the test never touches the real Telegram API
	client := &http.Client{Transport: rtFunc(func(req *http.Request) (*http.Response, error) {
		w := httptest.NewRecorder()
		if strings.Contains(req.URL.Host, "discord") {
			w.WriteHeader(http.StatusOK)
		} else {
			w.WriteHeader(http.StatusUnauthorized)
		}
		return w.Result(), nil
	})}

	err := Test(cfg, client)
	if err == nil {
		t.Fatal("Test returned nil when one notifier failed")
	}
	if !strings.Contains(err.Error(), "telegram") {
		t.Fatalf("expected failure naming telegram, got: %v", err)
	}
}

type rtFunc func(*http.Request) (*http.Response, error)

func (f rtFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
