package workflows

import (
	"context"
	"time"

	"go.laravel.com/model"
	"go.laravel.com/workflow"

	"app/actions"
	"app/models"
)

type Escalation struct {
	IncidentID  int64 `json:"incident_id"`
	GracePeriod int64 `json:"grace_period"`
}

func (w Escalation) Handle(run *workflow.Run) error {
	grace := time.Duration(w.GracePeriod) * time.Second
	if grace <= 0 {
		grace = 30 * time.Minute
	}

	if err := run.Sleep(grace, workflow.Named("grace period")); err != nil {
		return err
	}

	incident, err := run.Step("load incident", func(ctx context.Context) (models.Incident, error) {
		return model.Find[models.Incident](ctx, w.IncidentID)
	})
	if err != nil {
		return err
	}

	return run.Do("escalate", func(ctx context.Context) error {
		return actions.EscalateIncident(ctx, &incident)
	})
}
