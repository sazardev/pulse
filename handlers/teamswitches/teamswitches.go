package teamswitches

import (
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	teamctx "app/support/teams"
)

func Store(r *web.Request) *web.Response {
	team, err := model.FromRoute[models.Team](r, "team")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ViewTeam(&team)); err != nil {
		return web.Fail(err)
	}

	teamctx.SwitchTo(r, team.ID)

	return web.Redirect("/app")
}
