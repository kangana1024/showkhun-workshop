package service

import (
	"fmt"
	"math"
	"time"

	"github.com/kangana1024/showkhun-workshop/backend/internal/model"
)

// Baseline is the rolling statistic an anomaly rule compares a reading against.
// It is a transport- and storage-agnostic value so the evaluator stays pure.
type Baseline struct {
	// Count is the number of samples that formed the baseline.
	Count int
	// Mean and StdDev describe the baseline distribution.
	Mean   float64
	StdDev float64
}

// EvalInput is everything the pure evaluator needs to decide whether a rule
// fires for a single reading. Keeping it explicit (rather than reaching into a
// store) makes the core logic exhaustively unit-testable.
type EvalInput struct {
	Rule     model.AlertRule
	DeviceID string
	// Fields are the numeric values of the current reading.
	Fields map[string]float64
	// Now is the reading's timestamp.
	Now time.Time
	// PrevSeen is when the device last reported before this reading (zero if
	// unknown). Used by offline rules.
	PrevSeen time.Time
	// Baseline is the rolling stats for the rule's metric (used by anomaly rules).
	Baseline Baseline
}

// EvalResult is the outcome of evaluating one rule against one reading.
type EvalResult struct {
	Fired   bool
	Metric  string
	Value   float64
	Message string
}

// evaluateRule applies a single rule to a single reading. It is pure: no I/O, no
// clock access beyond the supplied Now. It returns Fired=false when the rule does
// not apply (e.g. the watched metric is absent) or the condition is not met.
func evaluateRule(in EvalInput) EvalResult {
	switch in.Rule.Type {
	case model.AlertRuleThreshold:
		return evalThreshold(in)
	case model.AlertRuleOffline:
		return evalOffline(in)
	case model.AlertRuleAnomaly:
		return evalAnomaly(in)
	default:
		return EvalResult{}
	}
}

// evalThreshold fires when the watched metric satisfies the operator/value test.
func evalThreshold(in EvalInput) EvalResult {
	metric := in.Rule.Condition.Metric
	v, ok := in.Fields[metric]
	if !ok {
		return EvalResult{}
	}
	if !compare(v, in.Rule.Condition.Operator, in.Rule.Condition.Value) {
		return EvalResult{}
	}
	return EvalResult{
		Fired:  true,
		Metric: metric,
		Value:  v,
		Message: fmt.Sprintf("%s on %s: %s = %.4g %s %.4g",
			in.Rule.Name, in.DeviceID, metric, v,
			operatorSymbol(in.Rule.Condition.Operator), in.Rule.Condition.Value),
	}
}

// evalOffline fires when the gap between this reading and the previous one for
// the device exceeds the configured window — i.e. the device had gone silent.
// PrevSeen being zero (first ever reading) never fires.
func evalOffline(in EvalInput) EvalResult {
	window := time.Duration(in.Rule.Condition.OfflineAfterSeconds) * time.Second
	if window <= 0 || in.PrevSeen.IsZero() {
		return EvalResult{}
	}
	gap := in.Now.Sub(in.PrevSeen)
	if gap < window {
		return EvalResult{}
	}
	return EvalResult{
		Fired:  true,
		Metric: "",
		Value:  gap.Seconds(),
		Message: fmt.Sprintf("%s on %s: device was silent for %s (threshold %s)",
			in.Rule.Name, in.DeviceID, gap.Round(time.Second), window),
	}
}

// evalAnomaly fires when the reading's z-score against the baseline exceeds the
// configured threshold. A baseline with fewer than two samples or zero deviation
// cannot produce a meaningful z-score, so it never fires.
func evalAnomaly(in EvalInput) EvalResult {
	metric := in.Rule.Condition.Metric
	v, ok := in.Fields[metric]
	if !ok {
		return EvalResult{}
	}
	if in.Baseline.Count < 2 || in.Baseline.StdDev <= 0 {
		return EvalResult{}
	}
	threshold := in.Rule.Condition.ZScoreThreshold
	if threshold <= 0 {
		return EvalResult{}
	}
	z := (v - in.Baseline.Mean) / in.Baseline.StdDev
	if math.Abs(z) < threshold {
		return EvalResult{}
	}
	return EvalResult{
		Fired:  true,
		Metric: metric,
		Value:  v,
		Message: fmt.Sprintf("%s on %s: %s = %.4g is anomalous (z=%.2f, baseline mean=%.4g sd=%.4g)",
			in.Rule.Name, in.DeviceID, metric, v, z, in.Baseline.Mean, in.Baseline.StdDev),
	}
}

// compare applies an operator between a measured value and a threshold.
func compare(v float64, op model.AlertOperator, threshold float64) bool {
	switch op {
	case model.AlertOperatorGreaterThan:
		return v > threshold
	case model.AlertOperatorGreaterThanEqual:
		return v >= threshold
	case model.AlertOperatorLessThan:
		return v < threshold
	case model.AlertOperatorLessThanEqual:
		return v <= threshold
	case model.AlertOperatorEqual:
		return v == threshold
	case model.AlertOperatorNotEqual:
		return v != threshold
	default:
		return false
	}
}

// operatorSymbol renders an operator for human-readable messages.
func operatorSymbol(op model.AlertOperator) string {
	switch op {
	case model.AlertOperatorGreaterThan:
		return ">"
	case model.AlertOperatorGreaterThanEqual:
		return ">="
	case model.AlertOperatorLessThan:
		return "<"
	case model.AlertOperatorLessThanEqual:
		return "<="
	case model.AlertOperatorEqual:
		return "=="
	case model.AlertOperatorNotEqual:
		return "!="
	default:
		return "?"
	}
}
