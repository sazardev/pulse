package board

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	teamctx "app/support/teams"
)

// Index shows the team's incidents as a kanban board grouped by status.
func Index(r *web.Request) *web.Response {
	team := teamctx.FromContext(r)

	incidents, err := model.Query[models.Incident]().
		Where("team_id", "=", team.ID).
		With("user").
		With("assignee").
		With("tags").
		Latest("created_at").
		Limit(200).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	columns := make([]map[string]any, 0, len(models.Statuses))
	for _, status := range models.Statuses {
		items := []models.Incident{}
		for _, incident := range incidents {
			if incident.Status == status {
				items = append(items, incident)
			}
		}
		columns = append(columns, map[string]any{"status": status, "incidents": items})
	}

	return inertia.Render("Board/Index", inertia.Props{
		"columns": columns,
	})
}
