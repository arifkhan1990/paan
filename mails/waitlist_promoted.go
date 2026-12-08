// Package mails holds the application's email types.
package mails

import (
	"fmt"

	"go.laravel.com/mail"
)

// WaitlistPromoted tells a member that a cancellation freed a place and their
// registration is now confirmed.
type WaitlistPromoted struct {
	MemberName string
	EventTitle string
	EventWhen  string
	EventVenue string
	EventSlug  string
}

func (m WaitlistPromoted) Build() mail.Message {
	return mail.Message{
		Subject: fmt.Sprintf("You're confirmed for %s", m.EventTitle),
		View:    "mails.waitlist-promoted",
		Data:    m,
	}
}
