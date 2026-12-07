package members

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	teamctx "app/support/teams"
)

type UpdateMember struct {
	Role string `json:"role"`
}

func (f *UpdateMember) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Role, rule.Required, rule.In(models.RoleAdmin, models.RoleMember)),
	)
}

func Update(r *web.Request) *web.Response {
	team := teamctx.FromContext(r)

	member, err := model.FromRoute[models.TeamMember](r, "member")
	if err != nil {
		return web.Fail(err)
	}
	if member.TeamID != team.ID || member.Role == models.RoleOwner {
		return web.Abort(404)
	}

	if err := auth.Authorize(r, models.AssignTeamRoles(team)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UpdateMember]()
	if err != nil {
		return web.Fail(err)
	}

	member.Role = form.Role
	if err := model.Save(r, &member); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Role updated.")

	return web.Redirect("/team")
}

func Destroy(r *web.Request) *web.Response {
	team := teamctx.FromContext(r)
	user := models.CurrentUser(r)

	member, err := model.FromRoute[models.TeamMember](r, "member")
	if err != nil {
		return web.Fail(err)
	}
	if member.TeamID != team.ID || member.Role == models.RoleOwner {
		return web.Abort(404)
	}

	if err := auth.Authorize(r, models.ManageTeamMembers(team)); err != nil {
		return web.Fail(err)
	}

	actorRole, _, err := models.MemberRole(r, team.ID, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	if member.Role == models.RoleAdmin && actorRole != models.RoleOwner {
		return web.Abort(403)
	}

	if err := model.Delete(r, &member); err != nil {
		return web.Fail(err)
	}

	if member.UserID == user.ID {
		r.Session().Forget("team_id")
	}

	inertia.Flash(r, "status", "Member removed.")

	return web.Redirect("/team")
}
