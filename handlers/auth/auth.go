// Package auth implements the PAAN auth endpoints from the API contract
// (docs/05-api/openapi.yaml: register, login, logout, session). The routes
// live in the web group because the session guard needs StartSession
// (docs/05-api/authentication.md §2).
package auth

import (
	"context"
	"errors"
	"net/http"

	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/models"
)

var errUnauthenticated = errors.New("Unauthenticated.")

// SessionResponse builds the AuthSession payload shared by register, login,
// session, and the email-verification endpoints (openapi.yaml AuthSession).
func SessionResponse(ctx context.Context, user *models.User) (map[string]any, error) {
	roles, permissions, scopes, err := effectiveAccess(ctx, user.ID)
	if err != nil {
		return nil, err
	}

	membership, err := membershipStatus(ctx, user.ID)
	if err != nil {
		return nil, err
	}

	status := "active"
	if user.SuspendedAt != nil {
		status = "suspended"
	}

	return map[string]any{
		"user": map[string]any{
			"id":                user.ID,
			"name":              user.Name,
			"email":             user.Email,
			"email_verified_at": user.EmailVerifiedAt,
			"status":            status,
		},
		"roles":                roles,
		"permissions":          permissions,
		"scopes":               scopes,
		"mfa":                  map[string]any{"enabled": false},
		"membership_status":    membership,
		"must_change_password": false,
	}, nil
}

// unauthenticated is the contract's 401 for every auth endpoint
// (openapi.yaml responses.Unauthenticated).
func unauthenticated() *web.Response {
	return web.Fail(&web.Error{Status: http.StatusUnauthorized, Err: errUnauthenticated})
}

// effectiveAccess reads the roles, permission strings, and department scopes
// that the user's assignments confer right now (RBAC: role + scope).
func effectiveAccess(ctx context.Context, userID int64) (roles, permissions []string, scopes any, err error) {
	roles, err = db.Table("role_assignments").
		Join("roles", "roles.id", "=", "role_assignments.role_id").
		Where("role_assignments.user_id", "=", userID).
		OrderBy("roles.name").
		Pluck[string](ctx, "roles.name")
	if err != nil {
		return nil, nil, nil, err
	}

	permissions, err = db.Table("role_assignments").
		Join("role_permissions", "role_permissions.role_id", "=", "role_assignments.role_id").
		Join("permissions", "permissions.id", "=", "role_permissions.permission_id").
		Where("role_assignments.user_id", "=", userID).
		Distinct().
		OrderBy("permissions.name").
		Pluck[string](ctx, "permissions.name")
	if err != nil {
		return nil, nil, nil, err
	}

	departments, err := db.Table("role_assignments").
		Where("user_id", "=", userID).
		WhereNotNull("department_id").
		Distinct().
		Pluck[uuid.UUID](ctx, "department_id")
	if err != nil {
		return nil, nil, nil, err
	}
	if len(departments) > 0 {
		scopes = map[string]any{"department_ids": departments}
	}

	return roles, permissions, scopes, nil
}

// membershipStatus reports the member's standing for the session payload;
// "none" means no membership row exists yet (verification still pending).
func membershipStatus(ctx context.Context, userID int64) (string, error) {
	statuses, err := db.Table("memberships").
		Where("user_id", "=", userID).
		Where("status", "=", "active").
		Pluck[string](ctx, "status")
	if err != nil {
		return "", err
	}
	if len(statuses) == 0 {
		return "none", nil
	}

	return statuses[0], nil
}
