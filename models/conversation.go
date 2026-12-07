package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/model"
)

const (
	ConversationGeneral = "general"
	ConversationPrivate = "private"
)

type Conversation struct {
	ID        int64     `json:"id"`
	TeamID    int64     `json:"team_id"`
	CreatedBy int64     `json:"created_by"`
	Name      *string   `json:"name"`
	Type      string    `json:"type" db:",default"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Team     *Team                `json:"team,omitzero" model:"belongs_to"`
	Creator  *User                `json:"creator,omitzero" model:"belongs_to,foreign_key=created_by"`
	Members  []ConversationMember `json:"members,omitzero" model:"has_many"`
	Messages []Message            `json:"messages,omitzero" model:"has_many"`
}

func (c *Conversation) IsGeneral() bool {
	return c.Type == ConversationGeneral
}

type ConversationMember struct {
	ID             int64      `json:"id"`
	ConversationID int64      `json:"conversation_id"`
	UserID         int64      `json:"user_id"`
	LastReadAt     *time.Time `json:"last_read_at"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`

	User         *User         `json:"user,omitzero" model:"belongs_to"`
	Conversation *Conversation `json:"conversation,omitzero" model:"belongs_to"`
}

// CanAccessConversation reports whether the user may read a conversation:
// any team member for the general chat, only members for private ones.
func CanAccessConversation(ctx context.Context, conversation *Conversation, userID int64) (bool, error) {
	teamMember, err := IsTeamMember(ctx, conversation.TeamID, userID)
	if err != nil || !teamMember {
		return false, err
	}
	if conversation.IsGeneral() {
		return true, nil
	}

	return model.Query[ConversationMember]().
		Where("conversation_id", "=", conversation.ID).
		Where("user_id", "=", userID).
		Exists(ctx)
}

func ViewConversation(conversation *Conversation) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		allowed, err := CanAccessConversation(ctx, conversation, user.ID)
		if err != nil {
			return err
		}
		if !allowed {
			return auth.DenyAsNotFound()
		}

		return auth.Allow(true)
	}
}

func PostInConversation(conversation *Conversation) auth.Ability[User] {
	return ViewConversation(conversation)
}
