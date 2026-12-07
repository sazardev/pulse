package teams

import (
	"context"
	"strconv"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type contextKey struct{}

// Resolve loads the current team from the session, falling back to the user's
// first team, and shares it with the rest of the request.
type Resolve struct{}

func (Resolve) Handle(r *web.Request, next web.Next) *web.Response {
	user := r.User[models.User]()

	team, err := current(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	if team == nil {
		if !user.IsOnboarded() {
			return web.Redirect("/onboarding")
		}

		return web.Redirect("/teams/create")
	}

	ctx := context.WithValue(r.Context(), contextKey{}, team)

	return next(r.WithContext(ctx))
}

func FromContext(ctx context.Context) *models.Team {
	team, _ := ctx.Value(contextKey{}).(*models.Team)

	return team
}

func SwitchTo(r *web.Request, teamID int64) {
	r.Session().Put("team_id", strconv.FormatInt(teamID, 10))
}

func current(r *web.Request, userID int64) (*models.Team, error) {
	if raw, ok := r.Session().Get("team_id").(string); ok && raw != "" {
		if id, err := strconv.ParseInt(raw, 10, 64); err == nil {
			team, err := teamForMember(r, userID, id)
			if err == nil {
				return team, nil
			}
			if !db.IsNotFound(err) {
				return nil, err
			}
		}
	}

	member, err := model.Query[models.TeamMember]().
		Where("user_id", "=", userID).
		Oldest("id").
		First(r)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, nil
		}

		return nil, err
	}

	team, err := model.Find[models.Team](r, member.TeamID)
	if err != nil {
		return nil, err
	}

	return &team, nil
}

func teamForMember(r *web.Request, userID, teamID int64) (*models.Team, error) {
	if _, err := model.Query[models.TeamMember]().
		Where("user_id", "=", userID).
		Where("team_id", "=", teamID).
		First(r); err != nil {
		return nil, err
	}

	team, err := model.Find[models.Team](r, teamID)
	if err != nil {
		return nil, err
	}

	return &team, nil
}
