package models

import (
	"time"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/db"
)

func (Achievement) TableName() string { return "recognition_achievements" }

func (Award) TableName() string { return "recognition_awards" }

func (Nomination) TableName() string { return "recognition_nominations" }

type Achievement struct {
	ID          uuid.UUID  `json:"id"`
	UserID      int64      `json:"user_id"`
	Title       string     `json:"title"`
	Type        string     `json:"type"`
	Description *string    `json:"description"`
	AchievedAt  *date.Date `json:"achieved_at"`
	Status      string     `json:"status" db:",default"`
	ApprovedBy  *int64     `json:"approved_by"`
	User        *User      `json:"user,omitzero" model:"belongs_to"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type Award struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Description *string   `json:"description"`
	Year        int64     `json:"year"`
	Status      string    `json:"status" db:",default"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type Nomination struct {
	ID          uuid.UUID `json:"id"`
	AwardID     uuid.UUID `json:"award_id"`
	NomineeID   int64     `json:"nominee_id"`
	NominatorID int64     `json:"nominator_id"`
	Reason      string    `json:"reason"`
	Status      string    `json:"status" db:",default"`
	DecidedBy   *int64    `json:"decided_by"`
	Nominee     *User     `json:"nominee,omitzero" model:"belongs_to"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type AuditLog struct {
	ID         uuid.UUID                `json:"id"`
	ActorID    *int64                   `json:"actor_id"`
	Action     string                   `json:"action"`
	EntityType string                   `json:"entity_type"`
	EntityID   *string                  `json:"entity_id"`
	Before     *db.JSON[map[string]any] `json:"before"`
	After      *db.JSON[map[string]any] `json:"after"`
	IPAddress  *string                  `json:"ip_address"`
	Actor      *User                    `json:"actor,omitzero" model:"belongs_to"`
	CreatedAt  time.Time                `json:"created_at"`
}

type SystemSetting struct {
	ID        uuid.UUID               `json:"id"`
	Key       string                  `json:"key"`
	Value     db.JSON[map[string]any] `json:"value"`
	UpdatedBy *int64                  `json:"updated_by"`
	CreatedAt time.Time               `json:"created_at"`
	UpdatedAt time.Time               `json:"updated_at"`
}

type ReportExport struct {
	ID          uuid.UUID  `json:"id"`
	Report      string     `json:"report"`
	Format      string     `json:"format" db:",default"`
	Status      string     `json:"status" db:",default"`
	Path        *string    `json:"path"`
	RequestedBy int64      `json:"requested_by"`
	CompletedAt *time.Time `json:"completed_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}
