package model

// AlertConditionRequest is the validated condition payload. Which fields are
// required depends on the rule Type; the service applies the per-type rule.
type AlertConditionRequest struct {
	Metric              string        `json:"metric"                validate:"omitempty,min=1,max=64,alphanumdash"`
	Operator            AlertOperator `json:"operator"              validate:"omitempty,oneof=gt gte lt lte eq neq"`
	Value               float64       `json:"value"`
	DurationSeconds     int           `json:"duration_seconds"      validate:"omitempty,min=0,max=86400"`
	OfflineAfterSeconds int           `json:"offline_after_seconds" validate:"omitempty,min=1,max=604800"`
	ZScoreThreshold     float64       `json:"zscore_threshold"      validate:"omitempty,min=0,max=100"`
}

// CreateAlertRuleRequest is the payload accepted when creating an alert rule.
type CreateAlertRuleRequest struct {
	Name            string                `json:"name"             validate:"required,min=1,max=200"`
	Description     string                `json:"description"      validate:"omitempty,max=1000"`
	Type            AlertRuleType         `json:"type"             validate:"required,oneof=threshold offline anomaly"`
	Condition       AlertConditionRequest `json:"condition"        validate:"required"`
	Severity        AlertSeverity         `json:"severity"         validate:"required,oneof=info warning critical"`
	DeviceID        string                `json:"device_id"        validate:"omitempty,min=3,max=128,alphanumdash"`
	CooldownSeconds int                   `json:"cooldown_seconds" validate:"omitempty,min=0,max=86400"`
	Enabled         *bool                 `json:"enabled"`
}

// UpdateAlertRuleRequest is the payload accepted when updating an alert rule.
// All fields are optional; only those present are applied.
type UpdateAlertRuleRequest struct {
	Name            *string                `json:"name"             validate:"omitempty,min=1,max=200"`
	Description     *string                `json:"description"      validate:"omitempty,max=1000"`
	Type            *AlertRuleType         `json:"type"             validate:"omitempty,oneof=threshold offline anomaly"`
	Condition       *AlertConditionRequest `json:"condition"        validate:"omitempty"`
	Severity        *AlertSeverity         `json:"severity"         validate:"omitempty,oneof=info warning critical"`
	DeviceID        *string                `json:"device_id"        validate:"omitempty,min=3,max=128,alphanumdash"`
	CooldownSeconds *int                   `json:"cooldown_seconds" validate:"omitempty,min=0,max=86400"`
	Enabled         *bool                  `json:"enabled"`
}
