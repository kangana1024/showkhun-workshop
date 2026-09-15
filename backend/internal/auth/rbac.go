package auth

import "github.com/kangana1024/showkhun-workshop/backend/internal/model"

// roleRank orders the roles so "at least" checks (operator implies viewer, admin
// implies operator) are a simple comparison. Unknown roles rank 0 and so satisfy
// no requirement.
var roleRank = map[model.UserRole]int{
	model.UserRoleViewer:   1,
	model.UserRoleOperator: 2,
	model.UserRoleAdmin:    3,
}

// RoleAtLeast reports whether role meets or exceeds required. The authorisation
// decision lives here (and is enforced server-side in the middleware); the
// client's role claim is never trusted for access control beyond cosmetics.
func RoleAtLeast(role, required model.UserRole) bool {
	return roleRank[role] >= roleRank[required] && roleRank[required] > 0
}

// Principal is the authenticated identity attached to a request after the auth
// middleware verifies the access token. Handlers read it to know who is acting.
type Principal struct {
	UserID string
	Role   model.UserRole
}
