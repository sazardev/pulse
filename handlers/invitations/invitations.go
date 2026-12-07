package invitations

import (
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/str"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/mails"
	"app/models"
	"app/services"
	teamctx "app/support/teams"
)

type StoreInvitation struct {
	Email string `json:"email" transform:"lowercase"`
	Role  string `json:"role"`
}

func (f *StoreInvitation) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Role, rule.Required, rule.In(models.RoleAdmin, models.RoleMember)),
	)
}

func Store(r *web.Request) *web.Response {
	team := teamctx.FromContext(r)

	if err := auth.Authorize(r, models.ManageTeamMembers(team)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[StoreInvitation]()
	if err != nil {
		return web.Fail(err)
	}

	user, err := model.Query[models.User]().Where("email", "=", form.Email).First(r)
	if err == nil {
		member, memberErr := model.Query[models.TeamMember]().
			Where("team_id", "=", team.ID).
			Where("user_id", "=", user.ID).
			Exists(r)
		if memberErr != nil {
			return web.Fail(memberErr)
		}
		if member {
			return web.Invalid("email", "This user is already a member of the team.")
		}
	} else if !db.IsNotFound(err) {
		return web.Fail(err)
	}

	pending, err := model.Query[models.Invitation]().
		Where("team_id", "=", team.ID).
		Where("email", "=", form.Email).
		Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if pending {
		return web.Invalid("email", "This email already has a pending invitation.")
	}

	invitation := models.Invitation{
		TeamID:    team.ID,
		InvitedBy: models.CurrentUser(r).ID,
		Email:     form.Email,
		Role:      form.Role,
		Token:     str.Random(48),
		ExpiresAt: date.Now(r).Add(7 * 24 * time.Hour),
	}
	if err := model.Create(r, &invitation); err != nil {
		return web.Fail(err)
	}

	url := services.From(r).AppURL + "/invitations/" + invitation.Token
	if err := mail.To(mail.Addr(invitation.Email)).Queue(r, mails.TeamInvitation{
		TeamName:    team.Name,
		InviterName: models.CurrentUser(r).Name,
		Role:        invitation.Role,
		URL:         url,
	}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Invitation sent.")

	return web.Back()
}

func Show(r *web.Request) *web.Response {
	invitation, err := findByToken(r)
	if err != nil {
		return web.Fail(err)
	}

	team, err := model.Find[models.Team](r, invitation.TeamID)
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)

	return inertia.Render("Invitations/Show", inertia.Props{
		"token":       invitation.Token,
		"email":       invitation.Email,
		"role":        invitation.Role,
		"teamName":    team.Name,
		"inviterName": inviterName(r, invitation.InvitedBy),
		"expired":     invitation.IsExpired(date.Now(r)),
		"matchesUser": strings.EqualFold(invitation.Email, user.Email),
	})
}

func Destroy(r *web.Request) *web.Response {
	team := teamctx.FromContext(r)

	invitation, err := model.FromRoute[models.Invitation](r, "invitation")
	if err != nil {
		return web.Fail(err)
	}
	if invitation.TeamID != team.ID {
		return web.Abort(404)
	}

	if err := auth.Authorize(r, models.ManageTeamMembers(team)); err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &invitation); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Invitation cancelled.")

	return web.Back()
}

func findByToken(r *web.Request) (models.Invitation, error) {
	return model.Query[models.Invitation]().
		Where("token", "=", r.PathValue("token")).
		First(r)
}

func inviterName(r *web.Request, userID int64) string {
	user, err := model.Find[models.User](r, userID)
	if err != nil {
		return "A teammate"
	}

	return user.Name
}
