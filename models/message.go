package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/model"
)

const (
	MessageKindMessage      = "message"
	MessageKindAnnouncement = "announcement"
)

var ReactionKeys = []string{"like", "love", "celebrate", "laugh", "eyes"}

type Message struct {
	ID             int64     `json:"id"`
	ConversationID int64     `json:"conversation_id"`
	UserID         int64     `json:"user_id"`
	ParentID       *int64    `json:"parent_id"`
	Kind           string    `json:"kind" db:",default"`
	Body           string    `json:"body"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`

	User         *User             `json:"user,omitzero" model:"belongs_to"`
	Parent       *Message          `json:"parent,omitzero" model:"belongs_to,foreign_key=parent_id"`
	Reactions    []MessageReaction `json:"reactions,omitzero" model:"has_many"`
	Conversation *Conversation     `json:"conversation,omitzero" model:"belongs_to"`
}

func (m *Message) IsAnnouncement() bool {
	return m.Kind == MessageKindAnnouncement
}

type MessageReaction struct {
	ID        int64     `json:"id"`
	MessageID int64     `json:"message_id"`
	UserID    int64     `json:"user_id"`
	Emoji     string    `json:"emoji"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	User *User `json:"user,omitzero" model:"belongs_to"`
}

func DeleteMessage(message *Message) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		if user.ID == message.UserID {
			return auth.Allow(true)
		}

		conversation, err := model.Find[Conversation](ctx, message.ConversationID)
		if err != nil {
			return err
		}

		role, member, err := MemberRole(ctx, conversation.TeamID, user.ID)
		if err != nil {
			return err
		}

		return auth.Allow(member && (role == RoleOwner || role == RoleAdmin))
	}
}
