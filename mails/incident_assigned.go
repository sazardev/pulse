package mails

import (
	"fmt"

	"go.laravel.com/mail"

	"app/models"
)

type IncidentAssigned struct {
	Incident models.Incident
	URL      string
	Assignee string
}

func (m IncidentAssigned) Build() mail.Message {
	return mail.Message{
		Subject: fmt.Sprintf("Assigned to you: %s", m.Incident.Title),
		View:    "mails.incident-assigned",
		Data:    m,
	}
}
