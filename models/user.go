package models

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/feature"
	"go.laravel.com/mail"
)

type User struct {
	ID              int64      `json:"id"`
	Name            string     `json:"name"`
	Email           string     `json:"email"`
	Username        *string    `json:"username"`
	AvatarPath      *string    `json:"avatar_path"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	OnboardedAt     *time.Time `json:"onboarded_at"`
	Provider        *string    `json:"-"`
	ProviderID      *string    `json:"-"`
	NotifyMentions  bool       `json:"notify_email_mentions"`
	NotifyAssigned  bool       `json:"notify_email_assignments"`
	NotifyComments  bool       `json:"notify_email_comments"`
	Password        string     `json:"-"`
	RememberToken   *string    `json:"-"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}

func (u User) MailAddress() mail.Address {
	return mail.Address{Name: u.Name, Email: u.Email}
}

func (u User) FeatureScope() string {
	return feature.KeyOf("User", u.ID)
}

func (u User) Handle() string {
	if u.Username != nil && *u.Username != "" {
		return *u.Username
	}

	return fmt.Sprintf("user%d", u.ID)
}

func (u User) Initials() string {
	initials := ""
	words := 0
	for _, part := range splitWords(u.Name) {
		if part == "" {
			continue
		}
		initials += string(part[0])
		words++
		if words == 2 {
			break
		}
	}

	if initials == "" {
		return "?"
	}

	return initials
}

func (u User) IsOnboarded() bool {
	return u.OnboardedAt != nil
}

func splitWords(name string) []string {
	words := []string{}
	current := ""
	for _, r := range name {
		if r == ' ' {
			words = append(words, current)
			current = ""
			continue
		}
		current += string(r)
	}
	words = append(words, current)

	return words
}
