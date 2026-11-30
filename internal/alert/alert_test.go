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
