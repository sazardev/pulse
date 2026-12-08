package events

import (
	"fmt"

	"go.laravel.com/broadcast"
)

type IncidentOpened struct {
	IncidentID int64
	Title      string
	Severity   string
}

type ActivityRecorded struct {
	ActivityID     int64  `json:"activity_id"`
	TeamID         int64  `json:"team_id"`
	IncidentID     int64  `json:"incident_id"`
	IncidentNumber string `json:"incident_number"`
	UserName       string `json:"user_name"`
	Action         string `json:"action"`
	Description    string `json:"description"`
}

func (e ActivityRecorded) BroadcastOn() []broadcast.Channel {
	return []broadcast.Channel{broadcast.Private(fmt.Sprintf("teams.%d", e.TeamID))}
}

type IncidentUpdated struct {
	IncidentID int64  `json:"incident_id"`
	Title      string `json:"title"`
	Status     string `json:"status"`
	Severity   string `json:"severity"`
}

func (e IncidentUpdated) BroadcastOn() []broadcast.Channel {
	return []broadcast.Channel{
		broadcast.Private(fmt.Sprintf("incidents.%d", e.IncidentID)),
	}
}

func (e IncidentUpdated) BroadcastAs() string {
	return "incident.updated"
}
