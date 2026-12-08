package mails

import (
	"fmt"

	"go.laravel.com/mail"

	"app/models"
)

type IncidentActivity struct {
	Incident models.Incident
	URL      string
	Actor    string
	Summary  string
}

func (m IncidentActivity) Build() mail.Message {
	return mail.Message{
		Subject: fmt.Sprintf("Update on %s: %s", m.Incident.Number(), m.Incident.Title),
		View:    "mails.incident-activity",
		Data:    m,
	}
}
