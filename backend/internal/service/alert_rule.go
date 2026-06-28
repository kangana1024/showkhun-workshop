package service

import (
	"context"
	"fmt"

	"github.com/kangana1024/showkhun-workshop/backend/internal/model"
	"github.com/kangana1024/showkhun-workshop/backend/internal/repository"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// AlertRuleService implements alert-rule CRUD on top of an AlertRuleRepository,
// applying the per-type semantic validation that struct tags cannot express.
type AlertRuleService struct {
	repo repository.AlertRuleRepository
}

// NewAlertRuleService constructs an AlertRuleService.
func NewAlertRuleService(repo repository.AlertRuleRepository) *AlertRuleService {
	return &AlertRuleService{repo: repo}
}

// AlertRuleListParams is the transport-agnostic input to List.
type AlertRuleListParams struct {
	Enabled  *bool
	Type     *model.AlertRuleType
	DeviceID string
	Limit    int64
	Offset   int64
}

// Create validates and persists a new rule.
func (s *AlertRuleService) Create(ctx context.Context, req model.CreateAlertRuleRequest) (*model.AlertRule, error) {
	cond := model.AlertCondition{
		Metric:              req.Condition.Metric,
		Operator:            req.Condition.Operator,
		Value:               req.Condition.Value,
		DurationSeconds:     req.Condition.DurationSeconds,
		OfflineAfterSeconds: req.Condition.OfflineAfterSeconds,
		ZScoreThreshold:     req.Condition.ZScoreThreshold,
	}
	if err := validateCondition(req.Type, cond); err != nil {
		return nil, err
	}

	rule := &model.AlertRule{
		Name:            req.Name,
		Description:     req.Description,
		Type:            req.Type,
		Condition:       cond,
		Severity:        req.Severity,
		DeviceID:        req.DeviceID,
		CooldownSeconds: req.CooldownSeconds,
		Enabled:         true,
	}
	if req.Enabled != nil {
		rule.Enabled = *req.Enabled
	}

	if err := s.repo.Create(ctx, rule); err != nil {
		return nil, mapRepoError(err)
	}
	return rule, nil
}

// GetByID returns a single rule by its ObjectID hex string.
func (s *AlertRuleService) GetByID(ctx context.Context, id string) (*model.AlertRule, error) {
	oid, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return nil, fmt.Errorf("%w: id is not a valid id", ErrInvalidInput)
	}
	r, err := s.repo.GetByID(ctx, oid)
	if err != nil {
		return nil, mapRepoError(err)
	}
	return r, nil
}

// List returns a page of rules plus the total match count.
func (s *AlertRuleService) List(ctx context.Context, p AlertRuleListParams) ([]model.AlertRule, int64, error) {
	rules, total, err := s.repo.List(ctx, repository.AlertRuleListParams{
		Filter: repository.AlertRuleFilter{Enabled: p.Enabled, Type: p.Type, DeviceID: p.DeviceID},
		Limit:  p.Limit,
		Offset: p.Offset,
	})
	if err != nil {
		return nil, 0, mapRepoError(err)
	}
	return rules, total, nil
}

// Update applies a validated partial update to an existing rule.
func (s *AlertRuleService) Update(ctx context.Context, id string, req model.UpdateAlertRuleRequest) (*model.AlertRule, error) {
	oid, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return nil, fmt.Errorf("%w: id is not a valid id", ErrInvalidInput)
	}

	// Load the current rule so condition/type validation can be applied against
	// the effective post-update shape.
	current, err := s.repo.GetByID(ctx, oid)
	if err != nil {
		return nil, mapRepoError(err)
	}

	effType := current.Type
	if req.Type != nil {
		effType = *req.Type
	}
	effCond := current.Condition
	if req.Condition != nil {
		effCond = model.AlertCondition{
			Metric:              req.Condition.Metric,
			Operator:            req.Condition.Operator,
			Value:               req.Condition.Value,
			DurationSeconds:     req.Condition.DurationSeconds,
			OfflineAfterSeconds: req.Condition.OfflineAfterSeconds,
			ZScoreThreshold:     req.Condition.ZScoreThreshold,
		}
	}
	if req.Type != nil || req.Condition != nil {
		if err := validateCondition(effType, effCond); err != nil {
			return nil, err
		}
	}

	fields := bson.M{}
	if req.Name != nil {
		fields["name"] = *req.Name
	}
	if req.Description != nil {
		fields["description"] = *req.Description
	}
	if req.Type != nil {
		fields["type"] = *req.Type
	}
	if req.Condition != nil {
		fields["condition"] = effCond
	}
	if req.Severity != nil {
		fields["severity"] = *req.Severity
	}
	if req.DeviceID != nil {
		fields["device_id"] = *req.DeviceID
	}
	if req.CooldownSeconds != nil {
		fields["cooldown_seconds"] = *req.CooldownSeconds
	}
	if req.Enabled != nil {
		fields["enabled"] = *req.Enabled
	}

	r, err := s.repo.Update(ctx, oid, fields)
	if err != nil {
		return nil, mapRepoError(err)
	}
	return r, nil
}

// Delete removes a rule by its ObjectID hex string.
func (s *AlertRuleService) Delete(ctx context.Context, id string) error {
	oid, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return fmt.Errorf("%w: id is not a valid id", ErrInvalidInput)
	}
	if err := s.repo.Delete(ctx, oid); err != nil {
		return mapRepoError(err)
	}
	return nil
}

// validateCondition enforces the per-type requirements struct tags cannot:
// threshold needs metric+operator, offline needs a positive window, anomaly
// needs metric+positive z-score threshold.
func validateCondition(t model.AlertRuleType, c model.AlertCondition) error {
	switch t {
	case model.AlertRuleThreshold:
		if c.Metric == "" {
			return fmt.Errorf("%w: threshold rule requires condition.metric", ErrInvalidInput)
		}
		if !c.Operator.Valid() {
			return fmt.Errorf("%w: threshold rule requires a valid condition.operator", ErrInvalidInput)
		}
	case model.AlertRuleOffline:
		if c.OfflineAfterSeconds <= 0 {
			return fmt.Errorf("%w: offline rule requires a positive condition.offline_after_seconds", ErrInvalidInput)
		}
	case model.AlertRuleAnomaly:
		if c.Metric == "" {
			return fmt.Errorf("%w: anomaly rule requires condition.metric", ErrInvalidInput)
		}
		if c.ZScoreThreshold <= 0 {
			return fmt.Errorf("%w: anomaly rule requires a positive condition.zscore_threshold", ErrInvalidInput)
		}
	default:
		return fmt.Errorf("%w: unknown rule type %q", ErrInvalidInput, t)
	}
	return nil
}
