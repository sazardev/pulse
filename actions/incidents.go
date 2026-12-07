package actions

import (
	"context"

	"go.laravel.com/event"
	"go.laravel.com/model"

	"app/events"
	"app/models"
)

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
