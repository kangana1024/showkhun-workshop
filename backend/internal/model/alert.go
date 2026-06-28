package model

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// AlertSeverity classifies how urgent a triggered alert is.
type AlertSeverity string

// Alert severity values.
const (
	AlertSeverityInfo     AlertSeverity = "info"
	AlertSeverityWarning  AlertSeverity = "warning"
	AlertSeverityCritical AlertSeverity = "critical"
)

// Valid reports whether s is a recognised alert severity.
func (s AlertSeverity) Valid() bool {
	switch s {
	case AlertSeverityInfo, AlertSeverityWarning, AlertSeverityCritical:
		return true
	default:
		return false
	}
}

// AlertOperator is the comparison applied between a metric and a threshold.
type AlertOperator string

// Alert operator values.
const (
	AlertOperatorGreaterThan      AlertOperator = "gt"
	AlertOperatorGreaterThanEqual AlertOperator = "gte"
	AlertOperatorLessThan         AlertOperator = "lt"
	AlertOperatorLessThanEqual    AlertOperator = "lte"
	AlertOperatorEqual            AlertOperator = "eq"
	AlertOperatorNotEqual         AlertOperator = "neq"
)

// Valid reports whether o is a recognised alert operator.
func (o AlertOperator) Valid() bool {
	switch o {
	case AlertOperatorGreaterThan, AlertOperatorGreaterThanEqual,
		AlertOperatorLessThan, AlertOperatorLessThanEqual,
		AlertOperatorEqual, AlertOperatorNotEqual:
		return true
	default:
		return false
	}
}

// AlertRuleType selects which evaluation strategy a rule uses.
type AlertRuleType string

// Alert rule types.
const (
	// AlertRuleThreshold fires when a metric crosses a fixed threshold.
	AlertRuleThreshold AlertRuleType = "threshold"
	// AlertRuleOffline fires when a device has not reported within a window.
	AlertRuleOffline AlertRuleType = "offline"
	// AlertRuleAnomaly fires when a metric deviates from a recent baseline by
	// more than a configured number of standard deviations (z-score).
	AlertRuleAnomaly AlertRuleType = "anomaly"
)

// Valid reports whether t is a recognised rule type.
func (t AlertRuleType) Valid() bool {
	switch t {
	case AlertRuleThreshold, AlertRuleOffline, AlertRuleAnomaly:
		return true
	default:
		return false
	}
}

// AlertCondition describes when an alert rule should fire. The fields used depend
// on the owning rule's Type:
//
//   - threshold: Metric, Operator, Value (Operator compares Metric vs Value).
//   - offline:   OfflineAfterSeconds (no reading within this window fires).
//   - anomaly:   Metric, ZScoreThreshold (and an internally-maintained baseline).
type AlertCondition struct {
	// Metric is the sensor field the rule watches, e.g. "temperature".
	Metric   string        `bson:"metric,omitempty"   json:"metric,omitempty"`
	Operator AlertOperator `bson:"operator,omitempty" json:"operator,omitempty"`
	Value    float64       `bson:"value,omitempty"    json:"value,omitempty"`

	// DurationSeconds is reserved for sustained-threshold semantics (a condition
	// that must hold for a period). It is carried through to history for context.
	DurationSeconds int `bson:"duration_seconds,omitempty" json:"duration_seconds,omitempty"`

	// OfflineAfterSeconds is used by offline rules: a device that has not produced
	// a reading for longer than this is considered offline.
	OfflineAfterSeconds int `bson:"offline_after_seconds,omitempty" json:"offline_after_seconds,omitempty"`

	// ZScoreThreshold is used by anomaly rules: the absolute z-score above which a
	// reading is flagged.
	ZScoreThreshold float64 `bson:"zscore_threshold,omitempty" json:"zscore_threshold,omitempty"`
}

// AlertRule defines a monitoring rule evaluated against incoming sensor data.
type AlertRule struct {
	ID          bson.ObjectID  `bson:"_id,omitempty"         json:"id"`
	Name        string         `bson:"name"                  json:"name"`
	Description string         `bson:"description,omitempty" json:"description,omitempty"`
	Type        AlertRuleType  `bson:"type"                  json:"type"`
	Condition   AlertCondition `bson:"condition"             json:"condition"`
	Severity    AlertSeverity  `bson:"severity"              json:"severity"`

	// DeviceID, when set, scopes the rule to a single device (matched against the
	// reading's device_id). Empty means the rule applies to every device.
	DeviceID string `bson:"device_id,omitempty" json:"device_id,omitempty"`

	// CooldownSeconds suppresses repeat alerts for the same rule+device within the
	// given window after a trigger.
	CooldownSeconds int           `bson:"cooldown_seconds,omitempty" json:"cooldown_seconds,omitempty"`
	Enabled         bool          `bson:"enabled"                    json:"enabled"`
	OwnerID         bson.ObjectID `bson:"owner_id,omitempty"         json:"owner_id,omitempty"`
	CreatedAt       time.Time     `bson:"created_at"                 json:"created_at"`
	UpdatedAt       time.Time     `bson:"updated_at"                 json:"updated_at"`
}

// CollectionName returns the MongoDB collection alert rules are stored in.
func (AlertRule) CollectionName() string { return "alert_rules" }

// AlertHistory is a persisted record of a single alert firing. The collection
// carries a TTL index on ExpiresAt so old alerts are purged automatically.
type AlertHistory struct {
	ID          bson.ObjectID `bson:"_id,omitempty"   json:"id"`
	RuleID      bson.ObjectID `bson:"rule_id"         json:"rule_id"`
	RuleName    string        `bson:"rule_name"       json:"rule_name"`
	Type        AlertRuleType `bson:"type"            json:"type"`
	DeviceID    string        `bson:"device_id"       json:"device_id"`
	Severity    AlertSeverity `bson:"severity"        json:"severity"`
	Metric      string        `bson:"metric,omitempty" json:"metric,omitempty"`
	Value       float64       `bson:"value,omitempty"  json:"value,omitempty"`
	Message     string        `bson:"message"         json:"message"`
	TriggeredAt time.Time     `bson:"triggered_at"    json:"triggered_at"`
	// ExpiresAt is the TTL anchor; documents are removed once it passes.
	ExpiresAt time.Time `bson:"expires_at"      json:"expires_at"`
}

// CollectionName returns the MongoDB collection alert history is stored in.
func (AlertHistory) CollectionName() string { return "alert_history" }
