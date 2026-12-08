package activity

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/events"
	"app/models"
	teamctx "app/support/teams"
)

// Index shows every recorded movement in the current team as a live feed.
func Index(r *web.Request) *web.Response {
	team := teamctx.FromContext(r)

	activities, err := model.Query[models.Activity]().
		Where("team_id", "=", team.ID).
		With("user").
		Latest("created_at").
		Limit(100).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Activity/Index", inertia.Props{
		"activities": inertia.Live(activities, events.ActivityRecorded{TeamID: team.ID}),
	})
}
