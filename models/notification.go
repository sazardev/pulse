package models

import "time"

type UserNotification struct {
	ID        int64      `json:"id"`
	UserID    int64      `json:"user_id"`
	Type      string     `json:"type"`
	Message   string     `json:"message"`
	URL       *string    `json:"url"`
	ReadAt    *time.Time `json:"read_at"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

func (n *UserNotification) IsRead() bool {
	return n.ReadAt != nil
}
