package tasks

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/jobs"
	"app/models"
)

// CheckSLAs escalates incidents whose SLA deadline has passed.
func CheckSLAs(ctx context.Context) error {
	now := date.Now(ctx)

	overdue, err := model.Query[models.Incident]().
		WhereNotNull("sla_due_at").
		Where("sla_due_at", "<", now).
		WhereNotIn("status", []string{models.StatusResolved, models.StatusClosed}).
		WhereNull("escalated_at").
		Get(ctx)
	if err != nil {
		return err
	}

	for _, incident := range overdue {
		escalated := now
		incident.EscalatedAt = &escalated
		if err := model.Save(ctx, &incident); err != nil {
			return err
		}

		if _, err := queue.Dispatch(ctx, jobs.EscalateIncident{IncidentID: incident.ID}); err != nil {
			return err
		}
	}

	return nil
}

// PruneNotifications deletes read notifications older than 30 days.
func PruneNotifications(ctx context.Context) error {
	cutoff := date.Now(ctx).Add(-30 * 24 * time.Hour)

	_, err := model.Query[models.UserNotification]().
		WhereNotNull("read_at").
		Where("created_at", "<", cutoff).
		Delete(ctx)

	return err
}
