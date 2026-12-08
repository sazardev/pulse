package bootstrap

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/features"
	"app/jobs"
	"app/listeners"
	"app/models"
	"app/resources"
	"app/routes"
	"app/services"
	"app/support/security"
	teamctx "app/support/teams"
	"app/workflows"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Health:   "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Proxies = []string{"127.0.0.1", "::1"}
			m.Web.Append(auth.Session[models.User]{})
			m.Web.Append(security.Headers{})
			m.API.Append(security.Headers{})

			m.Web.Append(inertia.Middleware{
				Share:     share,
				ErrorPage: "Error",
			})
		},
		Views: resources.Views,

		Drivers:    []db.Driver{postgres.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,
		Workflows: workflows.All,
		Features:  features.All,

		Searchable: []any{models.Incident{}},

		Password: rule.Password.Min(10).Letters().Numbers(),

		Head: head.Config{
			Defaults: head.Head{
				Title:       "Pulse",
				Description: "Multi-team incident management built with Laravel for Go.",
			},
		},

		Services: laravel.BuildServices(services.New),
	}
}

func share(r *web.Request) (inertia.Props, error) {
	var authUser any
	if user := models.CurrentUser(r); user != nil {
		authUser = map[string]any{
			"id":                user.ID,
			"name":              user.Name,
			"email":             user.Email,
			"username":          user.Username,
			"avatar_path":       user.AvatarPath,
			"email_verified_at": user.EmailVerifiedAt,
			"onboarded_at":      user.OnboardedAt,
		}
	}

	props := inertia.Props{
		"name":            config.From(r).App.Name,
		"status":          r.Session().Get("status"),
		"token":           r.Session().Get("token"),
		"auth":            map[string]any{"user": authUser},
		"socialProviders": services.From(r).SocialProviders,
	}

	if user := models.CurrentUser(r); user != nil {
		unread, err := model.Query[models.UserNotification]().
			Where("user_id", "=", user.ID).
			WhereNull("read_at").
			Count(r)
		if err != nil {
			return nil, err
		}
		props["unreadNotifications"] = unread

		teams, err := model.Query[models.TeamMember]().
			Where("user_id", "=", user.ID).
			With("team").
			Oldest("id").
			Get(r)
		if err != nil {
			return nil, err
		}
		props["myTeams"] = teams

		if team := teamctx.FromContext(r); team != nil {
			props["currentTeam"] = team
		}
	}

	return props, nil
}
