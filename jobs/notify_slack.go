package jobs

import (
	"context"
	"strconv"

	"go.laravel.com/model"
	"go.laravel.com/notification"

	"app/models"
	"app/notifications"
	"app/services"
)

// NotifySlack posts an incident to the team's Slack webhook when configured.
type NotifySlack struct {
	IncidentID int64
}

func (j NotifySlack) Handle(ctx context.Context) error {
	webhook := services.From(ctx).SlackWebhookURL
	if webhook == "" {
		return nil
	}

	incident, err := model.Find[models.Incident](ctx, j.IncidentID)
	if err != nil {
		return err
	}

	url := services.From(ctx).AppURL + "/incidents/" + strconv.FormatInt(incident.ID, 10)

	return notification.Send(ctx, notifications.IncidentSlack{Incident: incident, URL: url}, &notifications.SlackTarget{Webhook: webhook})
}
