package models

import "time"

type Activity struct {
	ID          int64     `json:"id"`
	IncidentID  int64     `json:"incident_id"`
	TeamID      *int64    `json:"team_id"`
	UserID      int64     `json:"user_id"`
	Action      string    `json:"action"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	User *User `json:"user,omitzero" model:"belongs_to"`
}
