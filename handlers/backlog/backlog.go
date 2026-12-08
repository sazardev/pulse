package backlog

import (
	"sort"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	teamctx "app/support/teams"
)

// Index lists every unresolved incident, most urgent first.
func Index(r *web.Request) *web.Response {
	team := teamctx.FromContext(r)

	incidents, err := model.Query[models.Incident]().
		Where("team_id", "=", team.ID).
		WhereNotIn("status", []string{models.StatusResolved, models.StatusClosed}).
		With("user").
		With("assignee").
		With("tags").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	sort.SliceStable(incidents, func(i, j int) bool {
		rankI, rankJ := models.SeverityRank(incidents[i].Severity), models.SeverityRank(incidents[j].Severity)
		if rankI != rankJ {
			return rankI > rankJ
		}

		dueI, dueJ := incidents[i].SLADueAt, incidents[j].SLADueAt
		if dueI != nil && dueJ != nil && !dueI.Equal(*dueJ) {
			return dueI.Before(*dueJ)
		}

		return incidents[i].CreatedAt.Before(incidents[j].CreatedAt)
	})

	return inertia.Render("Backlog/Index", inertia.Props{
		"incidents": incidents,
	})
}
