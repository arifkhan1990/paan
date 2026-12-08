package models

import (
	"time"
	"uuid"
)

type MentorshipStatus string

const (
	MentorshipPending   MentorshipStatus = "pending"
	MentorshipAccepted  MentorshipStatus = "accepted"
	MentorshipDeclined  MentorshipStatus = "declined"
	MentorshipCancelled MentorshipStatus = "cancelled"
	MentorshipCompleted MentorshipStatus = "completed"
)

type MentorProfile struct {
	ID          uuid.UUID `json:"id"`
	UserID      int64     `json:"user_id"`
	Headline    string    `json:"headline"`
	Expertise   string    `json:"expertise"`
	Capacity    int64     `json:"capacity" db:",default"`
	IsAvailable bool      `json:"is_available" db:",default"`
	User        *User     `json:"user,omitzero" model:"belongs_to"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type MentorshipRequest struct {
	ID          uuid.UUID        `json:"id"`
	RequesterID int64            `json:"requester_id"`
	MentorID    int64            `json:"mentor_id"`
	FocusArea   string           `json:"focus_area"`
	Message     *string          `json:"message"`
	Status      MentorshipStatus `json:"status" db:",default"`
	RespondedAt *time.Time       `json:"responded_at"`
	Requester   *User            `json:"requester,omitzero" model:"belongs_to"`
	Mentor      *User            `json:"mentor,omitzero" model:"belongs_to"`
	CreatedAt   time.Time        `json:"created_at"`
	UpdatedAt   time.Time        `json:"updated_at"`
}

type MentorshipMatch struct {
	ID        uuid.UUID           `json:"id"`
	RequestID uuid.UUID           `json:"request_id"`
	MentorID  int64               `json:"mentor_id"`
	MenteeID  int64               `json:"mentee_id"`
	Status    string              `json:"status" db:",default"`
	StartedAt *time.Time          `json:"started_at"`
	EndedAt   *time.Time          `json:"ended_at"`
	Mentor    *User               `json:"mentor,omitzero" model:"belongs_to"`
	Mentee    *User               `json:"mentee,omitzero" model:"belongs_to"`
	Sessions  []MentorshipSession `json:"sessions,omitzero" model:"has_many,foreign_key=match_id"`
	CreatedAt time.Time           `json:"created_at"`
	UpdatedAt time.Time           `json:"updated_at"`
}

type MentorshipSession struct {
	ID              uuid.UUID `json:"id"`
	MatchID         uuid.UUID `json:"match_id"`
	Title           string    `json:"title"`
	ScheduledAt     time.Time `json:"scheduled_at"`
	DurationMinutes int64     `json:"duration_minutes" db:",default"`
	MeetingLink     *string   `json:"meeting_link"`
	Status          string    `json:"status" db:",default"`
	Notes           *string   `json:"notes"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type MentorshipFeedback struct {
	ID        uuid.UUID `json:"id"`
	SessionID uuid.UUID `json:"session_id"`
	AuthorID  int64     `json:"author_id"`
	Rating    int64     `json:"rating"`
	Comments  *string   `json:"comments"`
	CreatedAt time.Time `json:"created_at"`
}
