package service

import (
	"testing"
	"time"

	"github.com/kangana1024/showkhun-workshop/backend/internal/model"
)

func thresholdRule(metric string, op model.AlertOperator, value float64) model.AlertRule {
	return model.AlertRule{
		Name:     "t",
		Type:     model.AlertRuleThreshold,
		Severity: model.AlertSeverityWarning,
		Condition: model.AlertCondition{
			Metric:   metric,
			Operator: op,
			Value:    value,
		},
	}
}

func TestEvaluateRule_Threshold(t *testing.T) {
	tests := []struct {
		name      string
		op        model.AlertOperator
		threshold float64
		value     float64
		present   bool
		wantFired bool
	}{
		{name: "gt fires above", op: model.AlertOperatorGreaterThan, threshold: 30, value: 31, present: true, wantFired: true},
		{name: "gt no fire at equal", op: model.AlertOperatorGreaterThan, threshold: 30, value: 30, present: true, wantFired: false},
		{name: "gte fires at equal", op: model.AlertOperatorGreaterThanEqual, threshold: 30, value: 30, present: true, wantFired: true},
		{name: "lt fires below", op: model.AlertOperatorLessThan, threshold: 10, value: 9, present: true, wantFired: true},
		{name: "lte fires at equal", op: model.AlertOperatorLessThanEqual, threshold: 10, value: 10, present: true, wantFired: true},
		{name: "eq fires", op: model.AlertOperatorEqual, threshold: 5, value: 5, present: true, wantFired: true},
		{name: "eq no fire", op: model.AlertOperatorEqual, threshold: 5, value: 6, present: true, wantFired: false},
		{name: "neq fires", op: model.AlertOperatorNotEqual, threshold: 5, value: 6, present: true, wantFired: true},
		{name: "neq no fire", op: model.AlertOperatorNotEqual, threshold: 5, value: 5, present: true, wantFired: false},
		{name: "metric absent never fires", op: model.AlertOperatorGreaterThan, threshold: 30, value: 99, present: false, wantFired: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			fields := map[string]float64{}
			if tc.present {
				fields["temperature"] = tc.value
			}
			res := evaluateRule(EvalInput{
				Rule:     thresholdRule("temperature", tc.op, tc.threshold),
				DeviceID: "dev-1",
				Fields:   fields,
				Now:      time.Now(),
			})
			if res.Fired != tc.wantFired {
				t.Fatalf("fired = %v, want %v", res.Fired, tc.wantFired)
			}
			if res.Fired {
				if res.Metric != "temperature" {
					t.Errorf("metric = %q, want temperature", res.Metric)
				}
				if res.Value != tc.value {
					t.Errorf("value = %v, want %v", res.Value, tc.value)
				}
				if res.Message == "" {
					t.Error("expected a non-empty message")
				}
			}
		})
	}
}

func TestEvaluateRule_Offline(t *testing.T) {
	base := time.Date(2026, 3, 26, 10, 0, 0, 0, time.UTC)
	rule := model.AlertRule{
		Name:      "offline",
		Type:      model.AlertRuleOffline,
		Severity:  model.AlertSeverityCritical,
		Condition: model.AlertCondition{OfflineAfterSeconds: 300},
	}

	tests := []struct {
		name      string
		prev      time.Time
		now       time.Time
		wantFired bool
	}{
		{name: "first reading (no prev) never fires", prev: time.Time{}, now: base, wantFired: false},
		{name: "within window no fire", prev: base, now: base.Add(4 * time.Minute), wantFired: false},
		{name: "at window boundary fires", prev: base, now: base.Add(5 * time.Minute), wantFired: true},
		{name: "past window fires", prev: base, now: base.Add(20 * time.Minute), wantFired: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			res := evaluateRule(EvalInput{
				Rule:     rule,
				DeviceID: "dev-1",
				Fields:   map[string]float64{"temperature": 25},
				Now:      tc.now,
				PrevSeen: tc.prev,
			})
			if res.Fired != tc.wantFired {
				t.Fatalf("fired = %v, want %v", res.Fired, tc.wantFired)
			}
		})
	}

	t.Run("zero window never fires", func(t *testing.T) {
		r := rule
		r.Condition.OfflineAfterSeconds = 0
		res := evaluateRule(EvalInput{Rule: r, DeviceID: "d", Now: base.Add(time.Hour), PrevSeen: base})
		if res.Fired {
			t.Fatal("offline rule with zero window should never fire")
		}
	})
}

func TestEvaluateRule_Anomaly(t *testing.T) {
	rule := model.AlertRule{
		Name:      "anomaly",
		Type:      model.AlertRuleAnomaly,
		Severity:  model.AlertSeverityWarning,
		Condition: model.AlertCondition{Metric: "temperature", ZScoreThreshold: 3.0},
	}

	tests := []struct {
		name      string
		baseline  Baseline
		value     float64
		present   bool
		wantFired bool
	}{
		{name: "within threshold no fire", baseline: Baseline{Count: 10, Mean: 25, StdDev: 2}, value: 28, present: true, wantFired: false},
		{name: "beyond threshold fires high", baseline: Baseline{Count: 10, Mean: 25, StdDev: 2}, value: 32, present: true, wantFired: true},
		{name: "beyond threshold fires low", baseline: Baseline{Count: 10, Mean: 25, StdDev: 2}, value: 18, present: true, wantFired: true},
		{name: "insufficient samples no fire", baseline: Baseline{Count: 1, Mean: 25, StdDev: 2}, value: 100, present: true, wantFired: false},
		{name: "zero stddev no fire", baseline: Baseline{Count: 10, Mean: 25, StdDev: 0}, value: 100, present: true, wantFired: false},
		{name: "metric absent no fire", baseline: Baseline{Count: 10, Mean: 25, StdDev: 2}, value: 100, present: false, wantFired: false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			fields := map[string]float64{}
			if tc.present {
				fields["temperature"] = tc.value
			}
			res := evaluateRule(EvalInput{
				Rule:     rule,
				DeviceID: "dev-1",
				Fields:   fields,
				Now:      time.Now(),
				Baseline: tc.baseline,
			})
			if res.Fired != tc.wantFired {
				t.Fatalf("fired = %v, want %v", res.Fired, tc.wantFired)
			}
		})
	}
}

func TestEvaluateRule_UnknownType(t *testing.T) {
	res := evaluateRule(EvalInput{
		Rule:   model.AlertRule{Type: model.AlertRuleType("bogus")},
		Fields: map[string]float64{"x": 1},
		Now:    time.Now(),
	})
	if res.Fired {
		t.Fatal("unknown rule type must not fire")
	}
}

func TestRollingStats(t *testing.T) {
	rs := newRollingStats(3)
	if got := rs.snapshot(); got.Count != 0 {
		t.Fatalf("empty count = %d, want 0", got.Count)
	}
	rs.add(2)
	rs.add(4)
	snap := rs.snapshot()
	if snap.Count != 2 || snap.Mean != 3 {
		t.Fatalf("snapshot = %+v, want count 2 mean 3", snap)
	}
	if snap.StdDev <= 0 {
		t.Errorf("stddev = %v, want > 0", snap.StdDev)
	}
	// Window of 3 evicts the oldest.
	rs.add(6)
	rs.add(8) // evicts 2; window now {4,6,8}
	snap = rs.snapshot()
	if snap.Count != 3 || snap.Mean != 6 {
		t.Fatalf("after eviction snapshot = %+v, want count 3 mean 6", snap)
	}
}
