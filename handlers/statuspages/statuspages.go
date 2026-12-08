package statuspages

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/cache"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type publicIncident struct {
	Number    string    `json:"number"`
	Title     string    `json:"title"`
	Status    string    `json:"status"`
	Severity  string    `json:"severity"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Show renders the public status page of a team, addressed by its slug.
func Show(r *web.Request) *web.Response {
	team, err := model.Query[models.Team]().
		Where("slug", "=", r.PathValue("team")).
		First(r)
	if err != nil {
		return web.Fail(err)
	}

	active, err := cache.Remember(r, fmt.Sprintf("status:%d:active", team.ID), 30*time.Second, func(ctx context.Context) ([]models.Incident, error) {
		return model.Query[models.Incident]().
			Where("team_id", "=", team.ID).
			WhereNotIn("status", []string{models.StatusResolved, models.StatusClosed}).
			Latest("created_at").
			Limit(20).
			Get(ctx)
	})
	if err != nil {
		return web.Fail(err)
	}

	resolved, err := cache.Remember(r, fmt.Sprintf("status:%d:resolved", team.ID), 30*time.Second, func(ctx context.Context) ([]models.Incident, error) {
		return model.Query[models.Incident]().
			Where("team_id", "=", team.ID).
			WhereIn("status", []string{models.StatusResolved, models.StatusClosed}).
			Latest("resolved_at").
			Limit(10).
			Get(ctx)
	})
	if err != nil {
		return web.Fail(err)
	}

	state := "operational"
	for _, incident := range active {
		switch incident.Severity {
		case models.SeverityCritical, models.SeverityHigh:
			state = "outage"
		case models.SeverityMedium:
			if state != "outage" {
				state = "degraded"
			}
		}
	}

	return inertia.Render("Status/Show", inertia.Props{
		"teamName": team.Name,
		"state":    state,
		"active":   toPublic(active),
		"resolved": toPublic(resolved),
	})
}

func toPublic(incidents []models.Incident) []publicIncident {
	out := make([]publicIncident, 0, len(incidents))
	for _, incident := range incidents {
		out = append(out, publicIncident{
			Number:    incident.Number(),
			Title:     incident.Title,
			Status:    incident.Status,
			Severity:  incident.Severity,
			UpdatedAt: incident.UpdatedAt,
		})
	}

	return out
}
