package notify

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/kangana1024/showkhun-workshop/backend/internal/model"
)

// WebhookConfig configures the Slack-compatible webhook notifier.
type WebhookConfig struct {
	// URL is the webhook endpoint. It is operator-configured (via env), never
	// taken from request input, and is validated for SSRF safety at construction.
	URL string
	// Timeout bounds a single delivery attempt.
	Timeout time.Duration
	// AllowPrivateHosts permits the URL to resolve to private/loopback addresses.
	// Off by default; enable only for trusted internal endpoints in development.
	AllowPrivateHosts bool
}

// WebhookNotifier posts alerts to a Slack-compatible incoming webhook (a JSON
// body with a "text" field plus structured attachments).
type WebhookNotifier struct {
	url    string
	client *http.Client
}

var _ Notifier = (*WebhookNotifier)(nil)

// NewWebhookNotifier validates the configured URL and builds a notifier. It
// returns an error (so the caller can refuse to start with a dangerous config)
// when the URL is malformed, uses an unsupported scheme, or — unless explicitly
// allowed — resolves to a private, loopback or link-local address (SSRF guard).
func NewWebhookNotifier(cfg WebhookConfig) (*WebhookNotifier, error) {
	if strings.TrimSpace(cfg.URL) == "" {
		return nil, fmt.Errorf("webhook: url is empty")
	}
	if err := validateWebhookURL(cfg.URL, cfg.AllowPrivateHosts); err != nil {
		return nil, err
	}

	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = 5 * time.Second
	}

	// A non-redirecting client prevents a 30x response from bouncing the request
	// to an attacker-chosen (possibly internal) location after the initial check.
	client := &http.Client{
		Timeout: timeout,
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	return &WebhookNotifier{url: cfg.URL, client: client}, nil
}

// Name implements Notifier.
func (w *WebhookNotifier) Name() string { return "webhook" }

// slackPayload is the Slack-compatible incoming-webhook body.
type slackPayload struct {
	Text        string            `json:"text"`
	Attachments []slackAttachment `json:"attachments,omitempty"`
}

type slackAttachment struct {
	Color  string       `json:"color,omitempty"`
	Title  string       `json:"title,omitempty"`
	Text   string       `json:"text,omitempty"`
	Fields []slackField `json:"fields,omitempty"`
	TS     int64        `json:"ts,omitempty"`
}

type slackField struct {
	Title string `json:"title"`
	Value string `json:"value"`
	Short bool   `json:"short"`
}

// Notify posts the event as a Slack-compatible message.
func (w *WebhookNotifier) Notify(ctx context.Context, e Event) error {
	payload := slackPayload{
		Text: fmt.Sprintf("[%s] %s", strings.ToUpper(string(e.Severity)), e.Message),
		Attachments: []slackAttachment{{
			Color: severityColor(e.Severity),
			Title: e.RuleName,
			Fields: []slackField{
				{Title: "Device", Value: e.DeviceID, Short: true},
				{Title: "Type", Value: string(e.Type), Short: true},
				{Title: "Metric", Value: e.Metric, Short: true},
				{Title: "Value", Value: fmt.Sprintf("%.4g", e.Value), Short: true},
			},
			TS: e.TriggeredAt.Unix(),
		}},
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("webhook: marshal payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, w.url, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("webhook: build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := w.client.Do(req)
	if err != nil {
		return fmt.Errorf("webhook: post: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode >= 300 {
		return fmt.Errorf("webhook: unexpected status %d", resp.StatusCode)
	}
	return nil
}

// severityColor maps a severity to a Slack attachment colour.
func severityColor(s model.AlertSeverity) string {
	switch s {
	case model.AlertSeverityCritical:
		return "#d50000"
	case model.AlertSeverityWarning:
		return "#ff9800"
	default:
		return "#2196f3"
	}
}

// validateWebhookURL enforces the SSRF allow-list on the configured URL.
func validateWebhookURL(raw string, allowPrivate bool) error {
	u, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("webhook: invalid url: %w", err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("webhook: unsupported url scheme %q (want http or https)", u.Scheme)
	}
	host := u.Hostname()
	if host == "" {
		return fmt.Errorf("webhook: url has no host")
	}
	if allowPrivate {
		return nil
	}

	// Resolve the host and reject if ANY resolved address is private/loopback/
	// link-local/unspecified — a defence against SSRF to internal services.
	ips, err := net.LookupIP(host)
	if err != nil {
		return fmt.Errorf("webhook: cannot resolve host %q: %w", host, err)
	}
	for _, ip := range ips {
		if isDisallowedIP(ip) {
			return fmt.Errorf("webhook: host %q resolves to a disallowed address %s", host, ip)
		}
	}
	return nil
}

// isDisallowedIP reports whether ip is in a range a webhook must not target.
func isDisallowedIP(ip net.IP) bool {
	if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() ||
		ip.IsLinkLocalMulticast() || ip.IsUnspecified() {
		return true
	}
	// Block the cloud metadata endpoint explicitly (link-local already covers it,
	// but make the intent obvious).
	if ip.Equal(net.ParseIP("169.254.169.254")) {
		return true
	}
	return false
}
