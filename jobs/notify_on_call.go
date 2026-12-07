package jobs

import (
	"context"
	"fmt"
	"strconv"

	"go.laravel.com/model"
	"go.laravel.com/notification"
	"go.laravel.com/sms"

	"app/models"
	"app/notifications"
	"app/services"
)

type NotifyOnCall struct {
	IncidentID int64
}

func (j NotifyOnCall) Handle(ctx context.Context) error {
	incident, err := model.Find[models.Incident](ctx, j.IncidentID)
	if err != nil {
		return err
	}

	team, err := model.Find[models.Team](ctx, incident.TeamID)
	if err != nil {
		return err
	}

	owner, err := model.Find[models.User](ctx, team.OwnerID)
	if err != nil {
		return err
	}

	svc := services.From(ctx)
	url := svc.AppURL + "/incidents/" + strconv.FormatInt(incident.ID, 10)
	notice := notifications.IncidentOpened{Incident: incident, URL: url}

	if err := notification.Send(ctx, notice, &owner); err != nil {
		return err
	}

	if svc.OnCallPhone != "" {
		return sms.To(svc.OnCallPhone).Send(ctx, fmt.Sprintf("%s - %s", notice.Text(), url))
	}

	return nil
}
