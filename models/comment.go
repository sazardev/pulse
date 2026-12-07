package models

import "time"

type Comment struct {
	ID         int64     `json:"id"`
	IncidentID int64     `json:"incident_id"`
	UserID     int64     `json:"user_id"`
	Body       string    `json:"body"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`

	Incident *Incident `json:"incident,omitzero" model:"belongs_to"`
	User     *User     `json:"user,omitzero" model:"belongs_to"`
}
