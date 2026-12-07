package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/model"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/apitokens"
	"app/handlers/incidents"
	"app/models"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)

	route.Middleware(auth.Via(apitokens.User)).Group(func(route *routing.Router) {
		route.Get("/incidents", incidentIndex).Middleware(middleware.ThrottlePerMinute(60))
	})
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}

func incidentIndex(r *web.Request) *web.Response {
	user := r.User[models.User]()

	teamIDs, err := models.TeamIDsFor(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}

	filters, err := r.Query[incidents.Filters]()
	if err != nil {
		return web.Fail(err)
	}

	query := model.Query[models.Incident]().
		WhereIn("team_id", teamIDs).
		Latest("created_at")
	if filters.Status != "" {
		query = query.Where("status", "=", filters.Status)
	}
	if filters.Severity != "" {
		query = query.Where("severity", "=", filters.Severity)
	}

	page, err := query.Paginate(r, r.Page(15))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(page)
}
