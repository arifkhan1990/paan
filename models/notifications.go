package models

import (
	"time"
	"uuid"
)

type Notification struct {
	ID        uuid.UUID  `json:"id"`
	UserID    int64      `json:"user_id"`
	Type      string     `json:"type"`
	Title     string     `json:"title"`
	Body      *string    `json:"body"`
	URL       *string    `json:"url"`
	ReadAt    *time.Time `json:"read_at"`
	CreatedAt time.Time  `json:"created_at"`
}

type NotificationPreference struct {
	ID        uuid.UUID `json:"id"`
	UserID    int64     `json:"user_id"`
	Category  string    `json:"category"`
	Channel   string    `json:"channel"`
	Enabled   bool      `json:"enabled" db:",default"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type NotificationTemplate struct {
	ID        uuid.UUID `json:"id"`
	Key       string    `json:"key"`
	Channel   string    `json:"channel" db:",default"`
	Subject   string    `json:"subject"`
	Body      string    `json:"body"`
	IsActive  bool      `json:"is_active" db:",default"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type NotificationDelivery struct {
	ID             uuid.UUID  `json:"id"`
	NotificationID *uuid.UUID `json:"notification_id"`
	Channel        string     `json:"channel"`
	Status         string     `json:"status" db:",default"`
	Error          *string    `json:"error"`
	SentAt         *time.Time `json:"sent_at"`
	CreatedAt      time.Time  `json:"created_at"`
}
