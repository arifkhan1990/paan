package models

import (
	"time"
	"uuid"

	"go.laravel.com/db"
)

type ScopeType string

const (
	ScopeGlobal     ScopeType = "global"
	ScopeDepartment ScopeType = "department"
)

type Role struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	DisplayName string    `json:"display_name"`
	Description *string   `json:"description"`
	IsSystem    bool      `json:"is_system" db:",default"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type Permission struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	DisplayName string    `json:"display_name"`
	Group       string    `json:"group"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type RolePermission struct {
	RoleID       uuid.UUID `json:"role_id"`
	PermissionID uuid.UUID `json:"permission_id"`
}

type RoleAssignment struct {
	ID           uuid.UUID  `json:"id"`
	UserID       int64      `json:"user_id"`
	RoleID       uuid.UUID  `json:"role_id"`
	ScopeType    ScopeType  `json:"scope_type" db:",default"`
	DepartmentID *uuid.UUID `json:"department_id"`
	StartsAt     *time.Time `json:"starts_at"`
	ExpiresAt    *time.Time `json:"expires_at"`
	GrantedBy    *int64     `json:"granted_by"`
	User         *User      `json:"user,omitzero" model:"belongs_to"`
	Role         *Role      `json:"role,omitzero" model:"belongs_to"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

type UserSecurityEvent struct {
	ID        uuid.UUID                `json:"id"`
	UserID    int64                    `json:"user_id"`
	EventType string                   `json:"event_type"`
	IPAddress *string                  `json:"ip_address"`
	UserAgent *string                  `json:"user_agent"`
	Metadata  *db.JSON[map[string]any] `json:"metadata"`
	CreatedAt time.Time                `json:"created_at"`
}

type UserConsent struct {
	ID            uuid.UUID  `json:"id"`
	UserID        int64      `json:"user_id"`
	ConsentKey    string     `json:"consent_key"`
	PolicyVersion string     `json:"policy_version"`
	Granted       bool       `json:"granted" db:",default"`
	GrantedAt     *time.Time `json:"granted_at"`
	WithdrawnAt   *time.Time `json:"withdrawn_at"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}
