package actions

import (
	"context"
	"errors"

	"go.laravel.com/date"
	"go.laravel.com/event"
	"go.laravel.com/model"

	"app/events"
	"app/models"
)

var ErrInvalidTransition = errors.New("invalid status transition")

// ChangeStatus moves an incident to a new status, stamping the matching
// timestamps and broadcasting the update.
func ChangeStatus(ctx context.Context, incident *models.Incident, status string) error {
	if !models.CanTransition(incident.Status, status) {
		return ErrInvalidTransition
	}

	now := date.Now(ctx)
	switch status {
	case models.StatusAcknowledged:
		incident.AcknowledgedAt = &now
	case models.StatusResolved:
		incident.ResolvedAt = &now
	case models.StatusClosed:
		incident.ClosedAt = &now
	case models.StatusOpen:
		incident.ResolvedAt = nil
		incident.ClosedAt = nil
	}
	incident.Status = status

	if err := model.Save(ctx, incident); err != nil {
		return err
	}

	return event.Dispatch(ctx, events.IncidentUpdated{
		IncidentID: incident.ID,
		Title:      incident.Title,
		Status:     incident.Status,
		Severity:   incident.Severity,
	})
}

func EscalateIncident(ctx context.Context, incident *models.Incident) error {
	if incident.IsResolved() || incident.Status == models.StatusAcknowledged {
		return nil
	}

	incident.Severity = nextSeverity(incident.Severity)
	if err := model.Save(ctx, incident); err != nil {
		return err
	}

	return event.Dispatch(ctx, events.IncidentUpdated{
		IncidentID: incident.ID,
		Title:      incident.Title,
		Status:     incident.Status,
		Severity:   incident.Severity,
	})
}

func nextSeverity(current string) string {
	switch current {
	case models.SeverityLow:
		return models.SeverityMedium
	case models.SeverityMedium:
		return models.SeverityHigh
	default:
		return models.SeverityCritical
	}
}
