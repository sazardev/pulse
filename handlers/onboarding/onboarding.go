package onboarding

import (
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	teams, err := model.Query[models.TeamMember]().Where("user_id", "=", user.ID).Count(r)
	if err != nil {
		return web.Fail(err)
	}

	incidents, err := model.Query[models.Incident]().Where("user_id", "=", user.ID).Count(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Onboarding/Show", inertia.Props{
		"hasTeam":     teams > 0,
		"hasIncident": incidents > 0,
		"hasUsername": user.Username != nil && *user.Username != "",
		"hasAvatar":   user.AvatarPath != nil,
		"onboarded":   user.IsOnboarded(),
	})
}

func Update(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	teams, err := model.Query[models.TeamMember]().Where("user_id", "=", user.ID).Count(r)
	if err != nil {
		return web.Fail(err)
	}
	if teams == 0 {
		return web.Invalid("team", "Create or join a team first.")
	}

	now := date.Now(r)
	user.OnboardedAt = &now
	if err := model.Save(r, user); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Welcome aboard!")

	return web.RedirectRoute("dashboard")
}
