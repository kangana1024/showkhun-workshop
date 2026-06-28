package repository

import (
	"context"
	"time"

	"github.com/kangana1024/showkhun-workshop/backend/internal/model"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// AlertRuleFilter narrows an alert-rule listing. All fields are optional and are
// applied as typed equality, never as a raw map — guarding against NoSQL
// injection in the same way the device filter does.
type AlertRuleFilter struct {
	// Enabled, when set, matches rules with that enabled state.
	Enabled *bool
	// Type, when set, matches rules of that evaluation type.
	Type *model.AlertRuleType
	// DeviceID, when set, matches rules scoped to that device.
	DeviceID string
}

// AlertRuleListParams bundles filtering and pagination for List.
type AlertRuleListParams struct {
	Filter AlertRuleFilter
	Limit  int64
	Offset int64
}

// AlertRuleRepository is the persistence contract for alert rules.
type AlertRuleRepository interface {
	// Create inserts a new rule, populating its ID and timestamps.
	Create(ctx context.Context, r *model.AlertRule) error

	// GetByID fetches a rule by its ObjectID. Returns ErrNotFound if absent.
	GetByID(ctx context.Context, id bson.ObjectID) (*model.AlertRule, error)

	// List returns rules matching params plus the total match count.
	List(ctx context.Context, params AlertRuleListParams) (rules []model.AlertRule, total int64, err error)

	// ListEnabledForDevice returns every enabled rule that applies to the given
	// device id: rules scoped to that device plus global (device-less) rules. It
	// is the hot-path query used by the alert engine on each reading.
	ListEnabledForDevice(ctx context.Context, deviceID string) ([]model.AlertRule, error)

	// Update applies the given field set to the rule identified by id.
	Update(ctx context.Context, id bson.ObjectID, fields bson.M) (*model.AlertRule, error)

	// Delete removes a rule by id. Returns ErrNotFound if absent.
	Delete(ctx context.Context, id bson.ObjectID) error
}

// AlertHistoryFilter narrows an alert-history listing.
type AlertHistoryFilter struct {
	RuleID   *bson.ObjectID
	DeviceID string
	Severity *model.AlertSeverity
}

// AlertHistoryListParams bundles filtering and pagination for the history list.
type AlertHistoryListParams struct {
	Filter AlertHistoryFilter
	Limit  int64
	Offset int64
}

// AlertHistoryRepository persists alert firings with a TTL so old records are
// purged automatically.
type AlertHistoryRepository interface {
	// Insert records a single alert firing.
	Insert(ctx context.Context, h *model.AlertHistory) error

	// LastTriggeredAt returns the time the given rule last fired for the given
	// device, or the zero time if it has not fired within the retained history.
	// It is used to enforce per-rule+device cooldown.
	LastTriggeredAt(ctx context.Context, ruleID bson.ObjectID, deviceID string) (time.Time, error)

	// List returns history matching params plus the total match count.
	List(ctx context.Context, params AlertHistoryListParams) (history []model.AlertHistory, total int64, err error)
}
