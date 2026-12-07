package jobs

import (
	"context"
	"strconv"

	"go.laravel.com/mail"
	"go.laravel.com/model"

	"app/mails"
	"app/models"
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

	svc := services.From(ctx)
	if svc.OnCallEmail == "" {
		return nil
	}

	return mail.To(mail.Addr(svc.OnCallEmail)).Send(ctx, mails.IncidentOpened{
		Incident: incident,
		URL:      svc.AppURL + "/incidents/" + strconv.FormatInt(incident.ID, 10),
	})
}
