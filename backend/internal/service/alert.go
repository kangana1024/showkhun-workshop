package service

import (
	"context"
	"math"
	"sync"
	"time"

	"github.com/kangana1024/showkhun-workshop/backend/internal/model"
	"github.com/kangana1024/showkhun-workshop/backend/internal/notify"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// alertRuleStore and alertHistoryStore are the slices of the repositories the
// engine depends on, kept narrow so the engine is easy to mock in tests.
type alertRuleStore interface {
	ListEnabledForDevice(ctx context.Context, deviceID string) ([]model.AlertRule, error)
}

type alertHistoryStore interface {
	Insert(ctx context.Context, h *model.AlertHistory) error
	LastTriggeredAt(ctx context.Context, ruleID bson.ObjectID, deviceID string) (time.Time, error)
}

// alertLogger is the minimal logging seam so the engine does not depend on zap
// directly and stays trivially testable.
type alertLogger interface {
	Warn(msg string, fields ...any)
}

// historyTTL is how long a fired alert is retained before the TTL index purges
// it; ExpiresAt on each record is stamped this far in the future.
const historyTTL = 90 * 24 * time.Hour

// AlertEngine evaluates incoming readings against the configured rules, persists
// firings (subject to per-rule+device cooldown) and dispatches notifications. It
// is invoked from the shared ingestion path so REST and MQTT readings are
// evaluated identically.
//
// It maintains two pieces of in-memory state, both bounded by the number of
// active devices: the last time each device reported (for offline rules) and a
// rolling baseline per device+metric (for anomaly rules). These are best-effort
// accelerators; losing them on restart only resets baselines, never correctness.
type AlertEngine struct {
	rules    alertRuleStore
	history  alertHistoryStore
	notifier notify.Notifier
	log      alertLogger
	ttl      time.Duration

	mu       sync.Mutex
	lastSeen map[string]time.Time
	baseline map[string]*rollingStats
}

// NewAlertEngine constructs an AlertEngine. notifier and log may be nil.
func NewAlertEngine(rules alertRuleStore, history alertHistoryStore, notifier notify.Notifier, log alertLogger) *AlertEngine {
	return &AlertEngine{
		rules:    rules,
		history:  history,
		notifier: notifier,
		log:      log,
		ttl:      historyTTL,
		lastSeen: make(map[string]time.Time),
		baseline: make(map[string]*rollingStats),
	}
}

// Evaluate runs every applicable rule for the reading. It never returns an error
// to the ingestion path: alerting is a side-channel and must not fail a write.
// Failures are logged instead.
func (e *AlertEngine) Evaluate(ctx context.Context, deviceID string, fields map[string]float64, now time.Time) {
	if e == nil {
		return
	}
	rules, err := e.rules.ListEnabledForDevice(ctx, deviceID)
	if err != nil {
		e.logWarn("alert: list rules failed", "device_id", deviceID, "error", err)
		// Still advance bookkeeping below so offline gaps stay accurate.
	}

	prevSeen := e.takeLastSeen(deviceID, now)

	for i := range rules {
		rule := rules[i]
		base := e.baselineFor(deviceID, rule)

		res := evaluateRule(EvalInput{
			Rule:     rule,
			DeviceID: deviceID,
			Fields:   fields,
			Now:      now,
			PrevSeen: prevSeen,
			Baseline: base,
		})
		if !res.Fired {
			continue
		}
		if e.inCooldown(ctx, rule, deviceID, now) {
			continue
		}
		e.record(ctx, rule, deviceID, res, now)
	}

	// Update anomaly baselines AFTER evaluation so a reading is scored against the
	// distribution that preceded it, not one that already includes it.
	e.updateBaselines(deviceID, rules, fields)
}

// takeLastSeen returns the previously-recorded last-seen time for the device and
// updates it to now.
func (e *AlertEngine) takeLastSeen(deviceID string, now time.Time) time.Time {
	e.mu.Lock()
	defer e.mu.Unlock()
	prev := e.lastSeen[deviceID]
	e.lastSeen[deviceID] = now
	return prev
}

// baselineFor returns a snapshot baseline for the rule's metric on the device.
func (e *AlertEngine) baselineFor(deviceID string, rule model.AlertRule) Baseline {
	if rule.Type != model.AlertRuleAnomaly || rule.Condition.Metric == "" {
		return Baseline{}
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	rs := e.baseline[baselineKey(deviceID, rule.Condition.Metric)]
	if rs == nil {
		return Baseline{}
	}
	return rs.snapshot()
}

// updateBaselines folds the reading's values into the rolling stats for any
// anomaly rule watching a present metric.
func (e *AlertEngine) updateBaselines(deviceID string, rules []model.AlertRule, fields map[string]float64) {
	e.mu.Lock()
	defer e.mu.Unlock()
	for i := range rules {
		r := rules[i]
		if r.Type != model.AlertRuleAnomaly || r.Condition.Metric == "" {
			continue
		}
		v, ok := fields[r.Condition.Metric]
		if !ok {
			continue
		}
		key := baselineKey(deviceID, r.Condition.Metric)
		rs := e.baseline[key]
		if rs == nil {
			rs = newRollingStats(anomalyWindow)
			e.baseline[key] = rs
		}
		rs.add(v)
	}
}

// inCooldown reports whether the rule recently fired for the device within its
// cooldown window. A repository error is treated as "not in cooldown" so a
// transient failure does not silently suppress alerts.
func (e *AlertEngine) inCooldown(ctx context.Context, rule model.AlertRule, deviceID string, now time.Time) bool {
	if rule.CooldownSeconds <= 0 {
		return false
	}
	last, err := e.history.LastTriggeredAt(ctx, rule.ID, deviceID)
	if err != nil {
		e.logWarn("alert: cooldown lookup failed", "rule_id", rule.ID.Hex(), "error", err)
		return false
	}
	if last.IsZero() {
		return false
	}
	return now.Sub(last) < time.Duration(rule.CooldownSeconds)*time.Second
}

// record persists the firing and dispatches a notification. Persistence failure
// is logged but does not abort notification, and vice versa.
func (e *AlertEngine) record(ctx context.Context, rule model.AlertRule, deviceID string, res EvalResult, now time.Time) {
	h := &model.AlertHistory{
		RuleID:      rule.ID,
		RuleName:    rule.Name,
		Type:        rule.Type,
		DeviceID:    deviceID,
		Severity:    rule.Severity,
		Metric:      res.Metric,
		Value:       res.Value,
		Message:     res.Message,
		TriggeredAt: now,
		ExpiresAt:   now.Add(e.ttl),
	}
	if err := e.history.Insert(ctx, h); err != nil {
		e.logWarn("alert: persist history failed", "rule_id", rule.ID.Hex(), "error", err)
	}

	if e.notifier == nil {
		return
	}
	evt := notify.Event{
		RuleName:    rule.Name,
		Type:        rule.Type,
		Severity:    rule.Severity,
		DeviceID:    deviceID,
		Metric:      res.Metric,
		Value:       res.Value,
		Message:     res.Message,
		TriggeredAt: now,
	}
	if err := e.notifier.Notify(ctx, evt); err != nil {
		e.logWarn("alert: notification failed", "rule_id", rule.ID.Hex(), "error", err)
	}
}

func (e *AlertEngine) logWarn(msg string, fields ...any) {
	if e.log != nil {
		e.log.Warn(msg, fields...)
	}
}

// baselineKey composes the in-memory baseline map key.
func baselineKey(deviceID, metric string) string {
	return deviceID + "\x00" + metric
}

// anomalyWindow is how many recent samples a rolling baseline retains.
const anomalyWindow = 100

// rollingStats keeps a fixed-size ring of recent values and reports mean/stddev.
type rollingStats struct {
	window int
	values []float64
}

func newRollingStats(window int) *rollingStats {
	if window < 2 {
		window = 2
	}
	return &rollingStats{window: window, values: make([]float64, 0, window)}
}

func (r *rollingStats) add(v float64) {
	if len(r.values) >= r.window {
		// Drop the oldest sample.
		r.values = append(r.values[:0], r.values[1:]...)
	}
	r.values = append(r.values, v)
}

func (r *rollingStats) snapshot() Baseline {
	n := len(r.values)
	if n == 0 {
		return Baseline{}
	}
	var sum float64
	for _, v := range r.values {
		sum += v
	}
	mean := sum / float64(n)
	var ss float64
	for _, v := range r.values {
		d := v - mean
		ss += d * d
	}
	// Sample standard deviation (n-1) when we have at least two points.
	std := 0.0
	if n > 1 {
		std = math.Sqrt(ss / float64(n-1))
	}
	return Baseline{Count: n, Mean: mean, StdDev: std}
}
