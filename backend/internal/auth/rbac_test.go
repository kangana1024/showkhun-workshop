package auth

import (
	"testing"

	"github.com/kangana1024/showkhun-workshop/backend/internal/model"
)

func TestRoleAtLeast(t *testing.T) {
	tests := []struct {
		name     string
		role     model.UserRole
		required model.UserRole
		want     bool
	}{
		{name: "admin satisfies admin", role: model.UserRoleAdmin, required: model.UserRoleAdmin, want: true},
		{name: "admin satisfies operator", role: model.UserRoleAdmin, required: model.UserRoleOperator, want: true},
		{name: "admin satisfies viewer", role: model.UserRoleAdmin, required: model.UserRoleViewer, want: true},
		{name: "operator satisfies viewer", role: model.UserRoleOperator, required: model.UserRoleViewer, want: true},
		{name: "operator satisfies operator", role: model.UserRoleOperator, required: model.UserRoleOperator, want: true},
		{name: "operator does NOT satisfy admin", role: model.UserRoleOperator, required: model.UserRoleAdmin, want: false},
		{name: "viewer satisfies viewer", role: model.UserRoleViewer, required: model.UserRoleViewer, want: true},
		{name: "viewer does NOT satisfy operator", role: model.UserRoleViewer, required: model.UserRoleOperator, want: false},
		{name: "viewer does NOT satisfy admin", role: model.UserRoleViewer, required: model.UserRoleAdmin, want: false},
		{name: "unknown role satisfies nothing", role: model.UserRole("ghost"), required: model.UserRoleViewer, want: false},
		{name: "unknown required is never satisfied", role: model.UserRoleAdmin, required: model.UserRole("ghost"), want: false},
		{name: "empty role", role: "", required: model.UserRoleViewer, want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := RoleAtLeast(tt.role, tt.required); got != tt.want {
				t.Fatalf("RoleAtLeast(%q, %q) = %v, want %v", tt.role, tt.required, got, tt.want)
			}
		})
	}
}
