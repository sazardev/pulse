package notifications

import (
	"fmt"
	"strings"

	"go.laravel.com/notification"

	"app/mails"
	"app/models"
)

type IncidentOpened struct {
	Incident models.Incident
	URL      string
}

func (n IncidentOpened) Messages(_ *models.User) (notification.Messages, error) {
	return notification.Messages{
		Mail: mails.IncidentOpened{Incident: n.Incident, URL: n.URL},
	}, nil
}

func (n IncidentOpened) Text() string {
	return fmt.Sprintf("[%s] %s", strings.ToUpper(n.Incident.Severity), n.Incident.Title)
}
