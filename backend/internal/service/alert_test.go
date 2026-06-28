package service

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/kangana1024/showkhun-workshop/backend/internal/model"
	"github.com/kangana1024/showkhun-workshop/backend/internal/notify"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// --- mocks ----------------------------------------------------------------

type mockRuleStore struct {
	rules []model.AlertRule
	err   error
}

func (m *mockRuleStore) ListEnabledForDevice(_ context.Context, _ string) ([]model.AlertRule, error) {
	return m.rules, m.err
}

type mockHistoryStore struct {
	mu       sync.Mutex
	inserted []model.AlertHistory
	last     map[string]time.Time // key: ruleHex+device
	lastErr  error
}

func newMockHistory() *mockHistoryStore {
	return &mockHistoryStore{last: make(map[string]time.Time)}
}

func (m *mockHistoryStore) Insert(_ context.Context, h *model.AlertHistory) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.inserted = append(m.inserted, *h)
	m.last[h.RuleID.Hex()+h.DeviceID] = h.TriggeredAt
	return nil
}

func (m *mockHistoryStore) LastTriggeredAt(_ context.Context, ruleID bson.ObjectID, deviceID string) (time.Time, error) {
	if m.lastErr != nil {
		return time.Time{}, m.lastErr
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.last[ruleID.Hex()+deviceID], nil
}

func (m *mockHistoryStore) count() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.inserted)
}

type mockNotifier struct {
	mu     sync.Mutex
	events []notify.Event
	err    error
}

func (m *mockNotifier) Notify(_ context.Context, e notify.Event) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.events = append(m.events, e)
	return m.err
}

func (m *mockNotifier) Name() string { return "mock" }

func (m *mockNotifier) count() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.events)
}

func ruleWithID(r model.AlertRule) model.AlertRule {
	r.ID = bson.NewObjectID()
	r.Enabled = true
	return r
}

// --- tests ----------------------------------------------------------------

func TestAlertEngine_ThresholdFiresAndPersists(t *testing.T) {
	rule := ruleWithID(thresholdRule("temperature", model.AlertOperatorGreaterThan, 30))
	rs := &mockRuleStore{rules: []model.AlertRule{rule}}
	hs := newMockHistory()
	nf := &mockNotifier{}

	eng := NewAlertEngine(rs, hs, nf, nil)
	eng.Evaluate(context.Background(), "dev-1", map[string]float64{"temperature": 35}, time.Now())

	if hs.count() != 1 {
		t.Fatalf("history inserts = %d, want 1", hs.count())
	}
	if nf.count() != 1 {
		t.Fatalf("notifications = %d, want 1", nf.count())
	}
	if hs.inserted[0].Severity != model.AlertSeverityWarning {
		t.Errorf("severity = %s, want warning", hs.inserted[0].Severity)
	}
	if hs.inserted[0].ExpiresAt.Before(hs.inserted[0].TriggeredAt) {
		t.Error("expires_at must be after triggered_at for the TTL index")
	}
}

func TestAlertEngine_NoFireWhenBelowThreshold(t *testing.T) {
	rule := ruleWithID(thresholdRule("temperature", model.AlertOperatorGreaterThan, 30))
	hs := newMockHistory()
	nf := &mockNotifier{}
	eng := NewAlertEngine(&mockRuleStore{rules: []model.AlertRule{rule}}, hs, nf, nil)

	eng.Evaluate(context.Background(), "dev-1", map[string]float64{"temperature": 20}, time.Now())

	if hs.count() != 0 || nf.count() != 0 {
		t.Fatalf("expected no fire, got history=%d notify=%d", hs.count(), nf.count())
	}
}

func TestAlertEngine_CooldownSuppressesRepeat(t *testing.T) {
	rule := ruleWithID(thresholdRule("temperature", model.AlertOperatorGreaterThan, 30))
	rule.CooldownSeconds = 600
	hs := newMockHistory()
	nf := &mockNotifier{}
	eng := NewAlertEngine(&mockRuleStore{rules: []model.AlertRule{rule}}, hs, nf, nil)

	t0 := time.Date(2026, 3, 26, 10, 0, 0, 0, time.UTC)
	eng.Evaluate(context.Background(), "dev-1", map[string]float64{"temperature": 35}, t0)
	// Second firing 5 minutes later is inside the 10-minute cooldown.
	eng.Evaluate(context.Background(), "dev-1", map[string]float64{"temperature": 36}, t0.Add(5*time.Minute))

	if hs.count() != 1 {
		t.Fatalf("history inserts = %d, want 1 (second suppressed by cooldown)", hs.count())
	}

	// After the cooldown elapses, it fires again.
	eng.Evaluate(context.Background(), "dev-1", map[string]float64{"temperature": 37}, t0.Add(11*time.Minute))
	if hs.count() != 2 {
		t.Fatalf("history inserts = %d, want 2 after cooldown elapsed", hs.count())
	}
}

func TestAlertEngine_OfflineUsesLastSeen(t *testing.T) {
	rule := ruleWithID(model.AlertRule{
		Name:      "offline",
		Type:      model.AlertRuleOffline,
		Severity:  model.AlertSeverityCritical,
		Condition: model.AlertCondition{OfflineAfterSeconds: 300},
	})
	hs := newMockHistory()
	eng := NewAlertEngine(&mockRuleStore{rules: []model.AlertRule{rule}}, hs, nil, nil)

	t0 := time.Date(2026, 3, 26, 10, 0, 0, 0, time.UTC)
	// First reading: no previous, must not fire.
	eng.Evaluate(context.Background(), "dev-1", map[string]float64{"t": 1}, t0)
	if hs.count() != 0 {
		t.Fatalf("first reading should not fire offline, got %d", hs.count())
	}
	// Next reading well past the window: the gap since the previous reading fires.
	eng.Evaluate(context.Background(), "dev-1", map[string]float64{"t": 1}, t0.Add(10*time.Minute))
	if hs.count() != 1 {
		t.Fatalf("late reading should fire offline, got %d", hs.count())
	}
}

func TestAlertEngine_AnomalyBaselineBuildsOverTime(t *testing.T) {
	rule := ruleWithID(model.AlertRule{
		Name:      "anomaly",
		Type:      model.AlertRuleAnomaly,
		Severity:  model.AlertSeverityWarning,
		Condition: model.AlertCondition{Metric: "temperature", ZScoreThreshold: 3.0},
	})
	hs := newMockHistory()
	eng := NewAlertEngine(&mockRuleStore{rules: []model.AlertRule{rule}}, hs, nil, nil)

	now := time.Now()
	// Feed a stable baseline around 25; none of these should fire (baseline is
	// scored before the current sample is folded in, and values are normal).
	for i := 0; i < 30; i++ {
		eng.Evaluate(context.Background(), "dev-1", map[string]float64{"temperature": 25 + float64(i%3) - 1}, now)
	}
	if hs.count() != 0 {
		t.Fatalf("stable values should not be anomalous, got %d", hs.count())
	}
	// A large spike now sits far outside the established baseline.
	eng.Evaluate(context.Background(), "dev-1", map[string]float64{"temperature": 80}, now)
	if hs.count() != 1 {
		t.Fatalf("spike should fire anomaly, got %d", hs.count())
	}
}

func TestAlertEngine_DeviceScopingAndGlobal(t *testing.T) {
	// The store mock returns whatever rules it is given; this test verifies the
	// engine evaluates every rule handed to it (scoping itself is a repo query,
	// tested at that layer). Here we confirm two matching rules both fire.
	r1 := ruleWithID(thresholdRule("temperature", model.AlertOperatorGreaterThan, 30))
	r2 := ruleWithID(thresholdRule("humidity", model.AlertOperatorGreaterThan, 70))
	hs := newMockHistory()
	eng := NewAlertEngine(&mockRuleStore{rules: []model.AlertRule{r1, r2}}, hs, nil, nil)

	eng.Evaluate(context.Background(), "dev-1", map[string]float64{"temperature": 35, "humidity": 80}, time.Now())
	if hs.count() != 2 {
		t.Fatalf("both rules should fire, got %d", hs.count())
	}
}

func TestAlertEngine_NilEngineSafe(t *testing.T) {
	var eng *AlertEngine
	// Must not panic.
	eng.Evaluate(context.Background(), "dev-1", map[string]float64{"t": 1}, time.Now())
}

func TestAlertEngine_RuleStoreErrorDoesNotPanic(t *testing.T) {
	hs := newMockHistory()
	eng := NewAlertEngine(&mockRuleStore{err: context.DeadlineExceeded}, hs, nil, nil)
	eng.Evaluate(context.Background(), "dev-1", map[string]float64{"t": 1}, time.Now())
	if hs.count() != 0 {
		t.Fatal("no rules should have fired on store error")
	}
}
