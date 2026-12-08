package models

import (
	"time"

	"uuid"
)

// AccountDataExport is a privacy request that produces a machine-readable copy
// of the member's own data (PA-08). The file lives on the private disk and is
// only downloadable by its owner.
type AccountDataExport struct {
	ID          uuid.UUID  `json:"id"`
	UserID      int64      `json:"user_id"`
	Status      string     `json:"status" db:",default"`
	Path        *string    `json:"-"`
	CompletedAt *time.Time `json:"completed_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

func (AccountDataExport) TableName() string { return "account_data_exports" }

// AccountDeletionRequest records an explicit, cancellable request. Nothing is
// erased until an authorized administrator approves it.
type AccountDeletionRequest struct {
	ID         uuid.UUID  `json:"id"`
	UserID     int64      `json:"user_id"`
	Reason     *string    `json:"reason"`
	Status     string     `json:"status" db:",default"`
	ReviewedBy *int64     `json:"reviewed_by"`
	DecidedAt  *time.Time `json:"decided_at"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}

func (AccountDeletionRequest) TableName() string { return "account_deletion_requests" }
