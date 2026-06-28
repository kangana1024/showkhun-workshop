package notify

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/kangana1024/showkhun-workshop/backend/internal/model"
)

func TestNewWebhookNotifier_URLValidation(t *testing.T) {
	tests := []struct {
		name         string
		url          string
		allowPrivate bool
		wantErr      bool
	}{
		{name: "empty rejected", url: "", wantErr: true},
		{name: "ftp scheme rejected", url: "ftp://example.com/hook", wantErr: true},
		{name: "file scheme rejected", url: "file:///etc/passwd", wantErr: true},
		{name: "no host rejected", url: "http://", wantErr: true},
		// SSRF guards (private hosts disallowed by default).
		{name: "loopback rejected", url: "http://127.0.0.1/hook", wantErr: true},
		{name: "localhost rejected", url: "http://localhost/hook", wantErr: true},
		{name: "metadata endpoint rejected", url: "http://169.254.169.254/latest/meta-data", wantErr: true},
		{name: "private 10.x rejected", url: "http://10.0.0.5/hook", wantErr: true},
		{name: "private 192.168 rejected", url: "http://192.168.1.1/hook", wantErr: true},
		// Private hosts allowed when explicitly opted in.
		{name: "loopback allowed with flag", url: "http://127.0.0.1/hook", allowPrivate: true, wantErr: false},
		// A public host should pass (resolution is required; use a stable one).
		{name: "public host allowed", url: "https://hooks.slack.com/services/T/B/X", wantErr: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := NewWebhookNotifier(WebhookConfig{URL: tc.url, AllowPrivateHosts: tc.allowPrivate})
			if tc.wantErr && err == nil {
				t.Fatalf("expected error for url %q", tc.url)
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("unexpected error for url %q: %v", tc.url, err)
			}
		})
	}
}

func TestWebhookNotifier_PostsSlackPayload(t *testing.T) {
	var got slackPayload
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method", http.StatusMethodNotAllowed)
			return
		}
		if ct := r.Header.Get("Content-Type"); ct != "application/json" {
			http.Error(w, "content-type", http.StatusBadRequest)
			return
		}
		_ = json.NewDecoder(r.Body).Decode(&got)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	// httptest server binds to loopback, so allow private hosts for the test.
	n, err := NewWebhookNotifier(WebhookConfig{URL: srv.URL, AllowPrivateHosts: true, Timeout: 2 * time.Second})
	if err != nil {
		t.Fatalf("construct: %v", err)
	}

	evt := Event{
		RuleName:    "High Temp",
		Type:        model.AlertRuleThreshold,
		Severity:    model.AlertSeverityCritical,
		DeviceID:    "dev-1",
		Metric:      "temperature",
		Value:       42.5,
		Message:     "temperature too high",
		TriggeredAt: time.Now(),
	}
	if err := n.Notify(context.Background(), evt); err != nil {
		t.Fatalf("notify: %v", err)
	}

	if !strings.Contains(got.Text, "CRITICAL") {
		t.Errorf("payload text = %q, want it to contain severity", got.Text)
	}
	if len(got.Attachments) != 1 || got.Attachments[0].Title != "High Temp" {
		t.Fatalf("attachment = %+v, want title 'High Temp'", got.Attachments)
	}
}

func TestWebhookNotifier_NonStatusOK(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	n, err := NewWebhookNotifier(WebhookConfig{URL: srv.URL, AllowPrivateHosts: true})
	if err != nil {
		t.Fatalf("construct: %v", err)
	}
	if err := n.Notify(context.Background(), Event{Message: "x"}); err == nil {
		t.Fatal("expected error on non-2xx response")
	}
}
