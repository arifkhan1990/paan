package models

import (
	"time"
	"uuid"

	"go.laravel.com/date"
)

func (Committee) TableName() string { return "governance_committees" }

func (Meeting) TableName() string { return "governance_meetings" }

func (Resolution) TableName() string { return "governance_resolutions" }

func (Complaint) TableName() string { return "governance_complaints" }

func (Election) TableName() string { return "governance_elections" }

type Committee struct {
	ID          uuid.UUID  `json:"id"`
	Name        string     `json:"name"`
	Slug        string     `json:"slug"`
	Description *string    `json:"description"`
	TermStart   *date.Date `json:"term_start"`
	TermEnd     *date.Date `json:"term_end"`
	IsActive    bool       `json:"is_active" db:",default"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type CommitteeMember struct {
	ID          uuid.UUID  `json:"id"`
	CommitteeID uuid.UUID  `json:"committee_id"`
	UserID      int64      `json:"user_id"`
	Position    string     `json:"position"`
	StartsAt    *date.Date `json:"starts_at"`
	EndsAt      *date.Date `json:"ends_at"`
	User        *User      `json:"user,omitzero" model:"belongs_to"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type Meeting struct {
	ID          uuid.UUID `json:"id"`
	Title       string    `json:"title"`
	ScheduledAt time.Time `json:"scheduled_at"`
	Location    *string   `json:"location"`
	Status      string    `json:"status" db:",default"`
	Minutes     *string   `json:"minutes"`
	CreatedBy   int64     `json:"created_by"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type Resolution struct {
	ID        uuid.UUID  `json:"id"`
	MeetingID *uuid.UUID `json:"meeting_id"`
	Title     string     `json:"title"`
	Body      string     `json:"body"`
	Status    string     `json:"status" db:",default"`
	CreatedBy int64      `json:"created_by"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

type Election struct {
	ID          uuid.UUID           `json:"id"`
	Title       string              `json:"title"`
	Slug        string              `json:"slug"`
	Description *string             `json:"description"`
	Status      string              `json:"status" db:",default"`
	OpensAt     *time.Time          `json:"opens_at"`
	ClosesAt    *time.Time          `json:"closes_at"`
	CreatedBy   int64               `json:"created_by"`
	Candidates  []ElectionCandidate `json:"candidates,omitzero" model:"has_many"`
	CreatedAt   time.Time           `json:"created_at"`
	UpdatedAt   time.Time           `json:"updated_at"`
}

type ElectionCandidate struct {
	ID         uuid.UUID `json:"id"`
	ElectionID uuid.UUID `json:"election_id"`
	UserID     int64     `json:"user_id"`
	Position   string    `json:"position"`
	Manifesto  *string   `json:"manifesto"`
	User       *User     `json:"user,omitzero" model:"belongs_to"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type ElectionBallot struct {
	ID          uuid.UUID `json:"id"`
	ElectionID  uuid.UUID `json:"election_id"`
	VoterID     int64     `json:"voter_id"`
	CandidateID uuid.UUID `json:"candidate_id"`
	CreatedAt   time.Time `json:"created_at"`
}

type Complaint struct {
	ID            uuid.UUID `json:"id"`
	ComplainantID int64     `json:"complainant_id"`
	Subject       string    `json:"subject"`
	Body          string    `json:"body"`
	Status        string    `json:"status" db:",default"`
	Resolution    *string   `json:"resolution"`
	HandledBy     *int64    `json:"handled_by"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}
