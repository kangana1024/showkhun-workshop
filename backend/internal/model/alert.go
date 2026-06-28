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

// AlertCondition describes when an alert rule should fire.
type AlertCondition struct {
	// Metric is the sensor field the rule watches, e.g. "temperature".
	Metric   string        `bson:"metric"   json:"metric"`
	Operator AlertOperator `bson:"operator" json:"operator"`
	Value    float64       `bson:"value"    json:"value"`
	// DurationSeconds is how long the condition must hold before firing.
	DurationSeconds int `bson:"duration_seconds,omitempty" json:"duration_seconds,omitempty"`
}

// AlertRule defines a monitoring rule evaluated against incoming sensor data.
type AlertRule struct {
	ID          bson.ObjectID  `bson:"_id,omitempty"         json:"id"`
	Name        string         `bson:"name"                  json:"name"`
	Description string         `bson:"description,omitempty" json:"description,omitempty"`
	Condition   AlertCondition `bson:"condition"             json:"condition"`
	Severity    AlertSeverity  `bson:"severity"              json:"severity"`
	// CooldownMinutes suppresses repeat alerts within the given window.
	CooldownMinutes int           `bson:"cooldown_minutes,omitempty" json:"cooldown_minutes,omitempty"`
	Enabled         bool          `bson:"enabled"                    json:"enabled"`
	OwnerID         bson.ObjectID `bson:"owner_id,omitempty"         json:"owner_id,omitempty"`
	LastTriggeredAt *time.Time    `bson:"last_triggered_at,omitempty" json:"last_triggered_at,omitempty"`
	CreatedAt       time.Time     `bson:"created_at"                 json:"created_at"`
	UpdatedAt       time.Time     `bson:"updated_at"                 json:"updated_at"`
}

// CollectionName returns the MongoDB collection alert rules are stored in.
func (AlertRule) CollectionName() string { return "alert_rules" }
