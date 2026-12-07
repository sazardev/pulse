package teams

import (
	"context"
	"errors"
	"fmt"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/str"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	teamctx "app/support/teams"
)

type StoreTeam struct {
	Name string `json:"name"`
}

func (f *StoreTeam) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(60)),
	)
}

type UpdateTeam struct {
	Name string `json:"name"`
}

func (f *UpdateTeam) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(60)),
	)
}

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	memberships, err := model.Query[models.TeamMember]().
		Where("user_id", "=", user.ID).
		With("team").
		Oldest("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	current := teamctx.FromContext(r)

	return inertia.Render("Teams/Index", inertia.Props{
		"memberships": memberships,
		"currentTeam": current,
	})
}

func Create(r *web.Request) *web.Response {
	return inertia.Render("Teams/Create", inertia.Props{})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreTeam]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)

	slug, err := uniqueSlug(r, form.Name)
	if err != nil {
		return web.Fail(err)
	}

	team := models.Team{OwnerID: user.ID, Name: form.Name, Slug: slug}
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Create(ctx, &team); err != nil {
			return err
		}

		member := models.TeamMember{TeamID: team.ID, UserID: user.ID, Role: models.RoleOwner}

		return model.Create(ctx, &member)
	})
	if err != nil {
		return web.Fail(err)
	}

	teamctx.SwitchTo(r, team.ID)
	inertia.Flash(r, "status", "Team created.")

	if !user.IsOnboarded() {
		return web.Redirect("/onboarding")
	}

	return web.Redirect("/team")
}

func Show(r *web.Request) *web.Response {
	team := teamctx.FromContext(r)
	user := models.CurrentUser(r)
	head.Merge(r, head.Head{Title: team.Name})

	if err := auth.Authorize(r, models.ViewTeam(team)); err != nil {
		return web.Fail(err)
	}

	members, err := model.Query[models.TeamMember]().
		Where("team_id", "=", team.ID).
		With("user").
		Oldest("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	invitations, err := model.Query[models.Invitation]().
		Where("team_id", "=", team.ID).
		Oldest("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	role, _, err := models.MemberRole(r, team.ID, user.ID)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Teams/Show", inertia.Props{
		"team":        team,
		"members":     members,
		"invitations": invitations,
		"role":        role,
		"canManage":   role == models.RoleOwner || role == models.RoleAdmin,
		"canAssign":   role == models.RoleOwner,
		"canDelete":   role == models.RoleOwner,
	})
}

func Update(r *web.Request) *web.Response {
	team := teamctx.FromContext(r)

	if err := auth.Authorize(r, models.UpdateTeam(team)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UpdateTeam]()
	if err != nil {
		return web.Fail(err)
	}

	team.Name = form.Name
	if err := model.Save(r, team); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Team updated.")

	return web.Redirect("/team")
}

func Destroy(r *web.Request) *web.Response {
	team := teamctx.FromContext(r)

	if err := auth.Authorize(r, models.DeleteTeam(team)); err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, team); err != nil {
		return web.Fail(err)
	}

	r.Session().Forget("team_id")
	inertia.Flash(r, "status", "Team deleted.")

	return web.Redirect("/teams")
}

func uniqueSlug(ctx context.Context, name string) (string, error) {
	base := str.Slug(name)
	if base == "" {
		base = "team"
	}

	for i := 1; i < 100; i++ {
		slug := base
		if i > 1 {
			slug = fmt.Sprintf("%s-%d", base, i)
		}

		exists, err := model.Query[models.Team]().Where("slug", "=", slug).Exists(ctx)
		if err != nil {
			return "", err
		}
		if !exists {
			return slug, nil
		}
	}

	return "", errors.New("could not find a unique team slug")
}
