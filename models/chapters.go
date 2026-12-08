package models

import (
	"time"
	"uuid"
)

type Chapter struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Slug        string    `json:"slug"`
	Type        string    `json:"type" db:",default"`
	Country     string    `json:"country"`
	City        *string   `json:"city"`
	Description *string   `json:"description"`
	Status      string    `json:"status" db:",default"`
	CreatedBy   int64     `json:"created_by"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type ChapterMembership struct {
	ID        uuid.UUID `json:"id"`
	ChapterID uuid.UUID `json:"chapter_id"`
	UserID    int64     `json:"user_id"`
	Role      string    `json:"role" db:",default"`
	Status    string    `json:"status" db:",default"`
	User      *User     `json:"user,omitzero" model:"belongs_to"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
