package jobs

import (
	"context"

	"go.laravel.com/model"

	"app/actions"
	"app/models"
)

type EscalateIncident struct {
	IncidentID int64
}

func (j EscalateIncident) Handle(ctx context.Context) error {
	incident, err := model.Find[models.Incident](ctx, j.IncidentID)
	if err != nil {
		return err
	}

	return actions.EscalateIncident(ctx, &incident)
}
