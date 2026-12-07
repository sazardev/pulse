package home

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
)

// Show renders the landing page for guests and sends signed-in users to their dashboard.
func Show(r *web.Request) *web.Response {
	if models.CurrentUser(r) != nil {
		return web.RedirectRoute("dashboard")
	}

	return inertia.Render("Landing", inertia.Props{})
}
