package invitationacceptances

import (
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	teamctx "app/support/teams"
)

func Store(r *web.Request) *web.Response {
	invitation, err := model.Query[models.Invitation]().
		Where("token", "=", r.PathValue("token")).
		First(r)
	if err != nil {
		return web.Fail(err)
	}

	if invitation.IsExpired(date.Now(r)) {
		return web.Abort(410)
	}

	user := models.CurrentUser(r)
	if !strings.EqualFold(invitation.Email, user.Email) {
		return web.Abort(403)
	}

	exists, err := model.Query[models.TeamMember]().
		Where("team_id", "=", invitation.TeamID).
		Where("user_id", "=", user.ID).
		Exists(r)
	if err != nil {
		return web.Fail(err)
	}

	if !exists {
		role := invitation.Role
		if role != models.RoleAdmin && role != models.RoleMember {
			role = models.RoleMember
		}

		member := models.TeamMember{TeamID: invitation.TeamID, UserID: user.ID, Role: role}
		if err := model.Create(r, &member); err != nil && !db.IsUniqueViolation(err) {
			return web.Fail(err)
		}
	}

	if err := model.Delete(r, &invitation); err != nil {
		return web.Fail(err)
	}

	teamctx.SwitchTo(r, invitation.TeamID)
	inertia.Flash(r, "status", "Welcome to the team!")

	return web.Redirect("/team")
}

func Destroy(r *web.Request) *web.Response {
	invitation, err := model.Query[models.Invitation]().
		Where("token", "=", r.PathValue("token")).
		First(r)
	if err != nil {
		return web.Fail(err)
	}

	if !strings.EqualFold(invitation.Email, models.CurrentUser(r).Email) {
		return web.Abort(403)
	}

	if err := model.Delete(r, &invitation); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Invitation declined.")

	return web.Redirect("/")
}
