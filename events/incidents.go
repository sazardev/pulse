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
