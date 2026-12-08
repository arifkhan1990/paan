package models

import (
	"time"
	"uuid"
)

type ConnectionStatus string

const (
	ConnectionPending   ConnectionStatus = "pending"
	ConnectionAccepted  ConnectionStatus = "accepted"
	ConnectionDeclined  ConnectionStatus = "declined"
	ConnectionWithdrawn ConnectionStatus = "withdrawn"
	ConnectionBlocked   ConnectionStatus = "blocked"
)

type Connection struct {
	ID          uuid.UUID        `json:"id"`
	RequesterID int64            `json:"requester_id"`
	AddresseeID int64            `json:"addressee_id"`
	Status      ConnectionStatus `json:"status" db:",default"`
	Message     *string          `json:"message"`
	RespondedAt *time.Time       `json:"responded_at"`
	Requester   *User            `json:"requester,omitzero" model:"belongs_to"`
	Addressee   *User            `json:"addressee,omitzero" model:"belongs_to"`
	CreatedAt   time.Time        `json:"created_at"`
	UpdatedAt   time.Time        `json:"updated_at"`
}

type UserBlock struct {
	ID            uuid.UUID `json:"id"`
	UserID        int64     `json:"user_id"`
	BlockedUserID int64     `json:"blocked_user_id"`
	Reason        *string   `json:"reason"`
	CreatedAt     time.Time `json:"created_at"`
}

type PostStatus string

const (
	PostPublished PostStatus = "published"
	PostHidden    PostStatus = "hidden"
	PostRemoved   PostStatus = "removed"
)

type Post struct {
	ID           uuid.UUID       `json:"id"`
	UserID       int64           `json:"user_id"`
	GroupID      *uuid.UUID      `json:"group_id"`
	SharedPostID *uuid.UUID      `json:"shared_post_id"`
	Body         string          `json:"body"`
	Visibility   Visibility      `json:"visibility" db:",default"`
	Status       PostStatus      `json:"status" db:",default"`
	User         *User           `json:"user,omitzero" model:"belongs_to"`
	Group        *CommunityGroup `json:"group,omitzero" model:"belongs_to"`
	SharedPost   *Post           `json:"shared_post,omitzero" model:"belongs_to"`
	Comments     []Comment       `json:"comments,omitzero" model:"has_many"`
	Reactions    []Reaction      `json:"reactions,omitzero" model:"has_many"`
	Media        []PostMedia     `json:"media,omitzero" model:"has_many"`
	CreatedAt    time.Time       `json:"created_at"`
	UpdatedAt    time.Time       `json:"updated_at"`
}

func (PostMedia) TableName() string { return "post_media" }

type PostMedia struct {
	ID        uuid.UUID `json:"id"`
	PostID    uuid.UUID `json:"post_id"`
	Path      string    `json:"path"`
	MimeType  string    `json:"mime_type"`
	SortOrder int64     `json:"sort_order" db:",default"`
	CreatedAt time.Time `json:"created_at"`
}

type Hashtag struct {
	ID        uuid.UUID `json:"id"`
	Tag       string    `json:"tag"`
	CreatedAt time.Time `json:"created_at"`
}

type Comment struct {
	ID        uuid.UUID  `json:"id"`
	PostID    uuid.UUID  `json:"post_id"`
	UserID    int64      `json:"user_id"`
	ParentID  *uuid.UUID `json:"parent_id"`
	Body      string     `json:"body"`
	User      *User      `json:"user,omitzero" model:"belongs_to"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

type Reaction struct {
	ID        uuid.UUID `json:"id"`
	PostID    uuid.UUID `json:"post_id"`
	UserID    int64     `json:"user_id"`
	Type      string    `json:"type" db:",default"`
	CreatedAt time.Time `json:"created_at"`
}

type ContentReport struct {
	ID             uuid.UUID  `json:"id"`
	ReporterID     int64      `json:"reporter_id"`
	ReportableType string     `json:"reportable_type"`
	ReportableID   uuid.UUID  `json:"reportable_id"`
	Reason         string     `json:"reason"`
	Details        *string    `json:"details"`
	Status         string     `json:"status" db:",default"`
	ResolvedBy     *int64     `json:"resolved_by"`
	ResolvedAt     *time.Time `json:"resolved_at"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

type CommunityGroup struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Slug        string    `json:"slug"`
	Description *string   `json:"description"`
	Visibility  string    `json:"visibility" db:",default"`
	CreatedBy   int64     `json:"created_by"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type CommunityMember struct {
	ID        uuid.UUID `json:"id"`
	GroupID   uuid.UUID `json:"group_id"`
	UserID    int64     `json:"user_id"`
	Role      string    `json:"role" db:",default"`
	Status    string    `json:"status" db:",default"`
	CreatedAt time.Time `json:"created_at"`
}
