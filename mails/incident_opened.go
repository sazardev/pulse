package mails

import (
	"fmt"
	"strings"

	"go.laravel.com/mail"

	"app/models"
)

type IncidentOpened struct {
	Incident models.Incident
	URL      string
}

func (m IncidentOpened) Build() mail.Message {
	incident := m.Incident

	return mail.Message{
		Subject: fmt.Sprintf("[%s] New incident: %s", strings.ToUpper(incident.Severity), incident.Title),
		View:    "mails.incident-opened",
		Data:    m,
	}
}
