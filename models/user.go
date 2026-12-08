package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/crypt"
	"go.laravel.com/mail"
)

type User struct {
	ID               int64                    `json:"id"`
	Name             string                   `json:"name"`
	Email            string                   `json:"email"`
	EmailVerifiedAt  *time.Time               `json:"email_verified_at"`
	SuspendedAt      *time.Time               `json:"suspended_at"`
	Password         string                   `json:"-"`
	RememberToken    *string                  `json:"-"`
	MfaSecret        *crypt.Encrypted[string] `json:"-" db:"mfa_secret"`
	MfaEnabledAt     *time.Time               `json:"mfa_enabled_at"`
	MfaRecoveryCodes *string                  `json:"-"`
	MfaLastUsedStep  *int64                   `json:"-"`
	CreatedAt        time.Time                `json:"created_at"`
	UpdatedAt        time.Time                `json:"updated_at"`
}

func (u User) MailAddress() mail.Address {
	return mail.Address{Name: u.Name, Email: u.Email}
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}
