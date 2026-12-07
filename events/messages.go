package events

import (
	"fmt"

	"go.laravel.com/broadcast"
)

type ChatUpdated struct {
	ConversationID int64 `json:"conversation_id"`
}

func (e ChatUpdated) BroadcastOn() []broadcast.Channel {
	return []broadcast.Channel{broadcast.Private(fmt.Sprintf("conversations.%d", e.ConversationID))}
}

type NotificationCreated struct {
	UserID  int64  `json:"user_id"`
	Message string `json:"message"`
	URL     string `json:"url"`
}

func (e NotificationCreated) BroadcastOn() []broadcast.Channel {
	return []broadcast.Channel{broadcast.Private(fmt.Sprintf("users.%d", e.UserID))}
}
