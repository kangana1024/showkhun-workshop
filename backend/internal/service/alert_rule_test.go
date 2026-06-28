package service

import (
	"context"
	"errors"
	"testing"

	"github.com/kangana1024/showkhun-workshop/backend/internal/model"
	"github.com/kangana1024/showkhun-workshop/backend/internal/repository"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// mockAlertRuleRepo is a minimal in-memory AlertRuleRepository for service tests.
type mockAlertRuleRepo struct {
	created *model.AlertRule
	getErr  error
	current *model.AlertRule
}

func (m *mockAlertRuleRepo) Create(_ context.Context, r *model.AlertRule) error {
	r.ID = bson.NewObjectID()
	m.created = r
	return nil
}
func (m *mockAlertRuleRepo) GetByID(_ context.Context, _ bson.ObjectID) (*model.AlertRule, error) {
	if m.getErr != nil {
		return nil, m.getErr
	}
	return m.current, nil
}
func (m *mockAlertRuleRepo) List(_ context.Context, _ repository.AlertRuleListParams) ([]model.AlertRule, int64, error) {
	return nil, 0, nil
}
func (m *mockAlertRuleRepo) ListEnabledForDevice(_ context.Context, _ string) ([]model.AlertRule, error) {
	return nil, nil
}
func (m *mockAlertRuleRepo) Update(_ context.Context, _ bson.ObjectID, fields bson.M) (*model.AlertRule, error) {
	r := *m.current
	return &r, nil
}
func (m *mockAlertRuleRepo) Delete(_ context.Context, _ bson.ObjectID) error { return nil }

func TestAlertRuleService_Create_Validation(t *testing.T) {
	tests := []struct {
		name    string
		req     model.CreateAlertRuleRequest
		wantErr bool
	}{
		{
			name: "valid threshold",
			req: model.CreateAlertRuleRequest{
				Name: "t", Type: model.AlertRuleThreshold, Severity: model.AlertSeverityWarning,
				Condition: model.AlertConditionRequest{Metric: "temperature", Operator: model.AlertOperatorGreaterThan, Value: 30},
			},
		},
		{
			name: "threshold missing metric",
			req: model.CreateAlertRuleRequest{
				Name: "t", Type: model.AlertRuleThreshold, Severity: model.AlertSeverityWarning,
				Condition: model.AlertConditionRequest{Operator: model.AlertOperatorGreaterThan, Value: 30},
			},
			wantErr: true,
		},
		{
			name: "threshold missing operator",
			req: model.CreateAlertRuleRequest{
				Name: "t", Type: model.AlertRuleThreshold, Severity: model.AlertSeverityWarning,
				Condition: model.AlertConditionRequest{Metric: "temperature", Value: 30},
			},
			wantErr: true,
		},
		{
			name: "valid offline",
			req: model.CreateAlertRuleRequest{
				Name: "o", Type: model.AlertRuleOffline, Severity: model.AlertSeverityCritical,
				Condition: model.AlertConditionRequest{OfflineAfterSeconds: 300},
			},
		},
		{
			name: "offline missing window",
			req: model.CreateAlertRuleRequest{
				Name: "o", Type: model.AlertRuleOffline, Severity: model.AlertSeverityCritical,
				Condition: model.AlertConditionRequest{},
			},
			wantErr: true,
		},
		{
			name: "valid anomaly",
			req: model.CreateAlertRuleRequest{
				Name: "a", Type: model.AlertRuleAnomaly, Severity: model.AlertSeverityWarning,
				Condition: model.AlertConditionRequest{Metric: "temperature", ZScoreThreshold: 3},
			},
		},
		{
			name: "anomaly missing threshold",
			req: model.CreateAlertRuleRequest{
				Name: "a", Type: model.AlertRuleAnomaly, Severity: model.AlertSeverityWarning,
				Condition: model.AlertConditionRequest{Metric: "temperature"},
			},
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			svc := NewAlertRuleService(&mockAlertRuleRepo{})
			_, err := svc.Create(context.Background(), tc.req)
			if tc.wantErr {
				if !errors.Is(err, ErrInvalidInput) {
					t.Fatalf("err = %v, want ErrInvalidInput", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func TestAlertRuleService_GetByID_InvalidID(t *testing.T) {
	svc := NewAlertRuleService(&mockAlertRuleRepo{})
	if _, err := svc.GetByID(context.Background(), "not-an-objectid"); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("err = %v, want ErrInvalidInput", err)
	}
}

func TestAlertRuleService_Create_DefaultsEnabled(t *testing.T) {
	repo := &mockAlertRuleRepo{}
	svc := NewAlertRuleService(repo)
	_, err := svc.Create(context.Background(), model.CreateAlertRuleRequest{
		Name: "t", Type: model.AlertRuleThreshold, Severity: model.AlertSeverityWarning,
		Condition: model.AlertConditionRequest{Metric: "temperature", Operator: model.AlertOperatorGreaterThan, Value: 30},
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if !repo.created.Enabled {
		t.Error("rule should default to enabled")
	}
}
