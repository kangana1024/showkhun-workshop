// Package notify dispatches triggered alerts to external destinations behind a
// small Notifier interface, so additional channels (email, SMS, ...) can be
// added without touching the alert engine.
package notify

import (
	"context"
	"time"

	"github.com/kangana1024/showkhun-workshop/backend/internal/model"
)

// Event is the channel-agnostic description of a triggered alert handed to a
// Notifier. It deliberately carries only non-sensitive fields — no tokens,
// device secrets or connection strings ever appear in a notification payload.
type Event struct {
	RuleName    string
	Type        model.AlertRuleType
	Severity    model.AlertSeverity
	DeviceID    string
	Metric      string
	Value       float64
	Message     string
	TriggeredAt time.Time
}

// Notifier delivers an alert event to a destination. Implementations must respect
// the context deadline and must not block indefinitely.
type Notifier interface {
	// Notify delivers the event. A returned error means delivery failed; the
	// caller logs it but does not fail the ingestion path over it.
	Notify(ctx context.Context, e Event) error
	// Name identifies the notifier for logging.
	Name() string
}

// Multi fans an event out to several notifiers, collecting the first error (if
// any) while still attempting every notifier.
type Multi struct {
	notifiers []Notifier
}

// NewMulti builds a Multi from the given notifiers (nil entries are skipped).
func NewMulti(notifiers ...Notifier) *Multi {
	out := make([]Notifier, 0, len(notifiers))
	for _, n := range notifiers {
		if n != nil {
			out = append(out, n)
		}
	}
	return &Multi{notifiers: out}
}

// Len reports how many notifiers are configured.
func (m *Multi) Len() int { return len(m.notifiers) }

// Notify delivers e to every configured notifier.
func (m *Multi) Notify(ctx context.Context, e Event) error {
	var firstErr error
	for _, n := range m.notifiers {
		if err := n.Notify(ctx, e); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}

// Name implements Notifier.
func (m *Multi) Name() string { return "multi" }
