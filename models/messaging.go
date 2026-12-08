package models

import (
	"time"
	"uuid"
)

type Conversation struct {
	ID            uuid.UUID            `json:"id"`
	Type          string               `json:"type" db:",default"`
	Subject       *string              `json:"subject"`
	CreatedBy     int64                `json:"created_by"`
	LastMessageAt *time.Time           `json:"last_message_at"`
	Messages      []Message            `json:"messages,omitzero" model:"has_many"`
	Members       []ConversationMember `json:"members,omitzero" model:"has_many"`
	CreatedAt     time.Time            `json:"created_at"`
	UpdatedAt     time.Time            `json:"updated_at"`
}

type ConversationMember struct {
	ID             uuid.UUID  `json:"id"`
	ConversationID uuid.UUID  `json:"conversation_id"`
	UserID         int64      `json:"user_id"`
	Role           string     `json:"role" db:",default"`
	LastReadAt     *time.Time `json:"last_read_at"`
	CreatedAt      time.Time  `json:"created_at"`
}

type Message struct {
	ID             uuid.UUID           `json:"id"`
	ConversationID uuid.UUID           `json:"conversation_id"`
	SenderID       int64               `json:"sender_id"`
	Body           string              `json:"body"`
	Sender         *User               `json:"sender,omitzero" model:"belongs_to"`
	Attachments    []MessageAttachment `json:"attachments,omitzero" model:"has_many"`
	CreatedAt      time.Time           `json:"created_at"`
	UpdatedAt      time.Time           `json:"updated_at"`
}

type MessageAttachment struct {
	ID               uuid.UUID `json:"id"`
	MessageID        uuid.UUID `json:"message_id"`
	Path             string    `json:"path"`
	OriginalFilename string    `json:"original_filename"`
	MimeType         string    `json:"mime_type"`
	SizeBytes        int64     `json:"size_bytes"`
	CreatedAt        time.Time `json:"created_at"`
}

type MessageReport struct {
	ID         uuid.UUID `json:"id"`
	MessageID  uuid.UUID `json:"message_id"`
	ReporterID int64     `json:"reporter_id"`
	Reason     string    `json:"reason"`
	Status     string    `json:"status" db:",default"`
	CreatedAt  time.Time `json:"created_at"`
}
