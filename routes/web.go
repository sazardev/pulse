package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/activity"
	"app/handlers/announcements"
	"app/handlers/attachments"
	"app/handlers/backlog"
	"app/handlers/board"
	"app/handlers/comments"
	"app/handlers/conversations"
	"app/handlers/duplicates"
	"app/handlers/exports"
	"app/handlers/home"
	"app/handlers/incidentassignments"
	"app/handlers/incidents"
	"app/handlers/incidentstatuses"
	"app/handlers/invitationacceptances"
	"app/handlers/invitations"
	"app/handlers/members"
	"app/handlers/messages"
	"app/handlers/notifications"
	"app/handlers/onboarding"
	"app/handlers/passwords"
	"app/handlers/postmortems"
	"app/handlers/reactions"
	"app/handlers/registrations"
	"app/handlers/sessions"
	"app/handlers/settings"
	"app/handlers/sociallogin"
	"app/handlers/statuspages"
	"app/handlers/tags"
	"app/handlers/teams"
	"app/handlers/teamswitches"
	"app/handlers/tokens"
	"app/handlers/verification"
	"app/handlers/watchers"
	teamctx "app/support/teams"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", home.Show)
	route.Get("/status/{team}", statuspages.Show)

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store)
		route.Get("/register", registrations.Create).Name("register")
		route.Post("/register", registrations.Store)
		route.Get("/forgot-password", passwords.ShowForgotPassword)
		route.Post("/forgot-password", passwords.SendResetLink).
			Middleware(middleware.ThrottlePerMinute(5).WithBucket("forgot-password"))
		route.Get("/reset-password/{token}", passwords.ShowResetPassword).Name("password.reset")
		route.Post("/reset-password", passwords.ResetPassword)
		route.Get("/auth/{provider}/redirect", sociallogin.Redirect)
		route.Get("/auth/{provider}/callback", sociallogin.Callback)
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/email/verify", verification.Notice).Name("verification.notice")
		route.Post("/email/verification-notification", verification.Resend).
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("verification-resend"))
		route.Get("/email/verify/{id}/{hash}", verification.Verify).Name("verification.verify").
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("verification-verify"))

		route.Post("/logout", sessions.Destroy).Name("logout")

		route.Get("/teams", teams.Index)
		route.Get("/teams/create", teams.Create)
		route.Post("/teams", teams.Store)
		route.Post("/teams/{team}/switch", teamswitches.Store).Name("teamswitches.store")

		route.Get("/onboarding", onboarding.Show)
		route.Post("/onboarding", onboarding.Update)

		route.Get("/notifications", notifications.Index)
		route.Put("/notifications", notifications.Update)
		route.Put("/notifications/{notification}", notifications.Destroy).Name("notifications.read")

		route.Post("/settings/avatar", settings.UpdateAvatarHandler)
		route.Delete("/settings/avatar", settings.DestroyAvatarHandler)
		route.Get("/settings/profile", settings.Profile)
		route.Put("/settings/profile", settings.UpdateProfileHandler)
		route.Put("/settings/notifications", settings.UpdateNotificationsHandler)
		route.Get("/settings/security", settings.Security)
		route.Put("/settings/password", settings.UpdatePasswordHandler)
		route.Delete("/settings/sessions", settings.DestroySessionsHandler)
		route.Delete("/settings/account", settings.DestroyAccountHandler)
		route.Get("/settings/tokens", tokens.Index)
		route.Post("/settings/tokens", tokens.Store).Middleware(auth.RequireVerifiedEmail{}, middleware.ThrottlePerMinute(10).WithBucket("tokens"))
		route.Delete("/settings/tokens/{token}", tokens.Destroy).Name("tokens.destroy")

		route.Get("/invitations/{token}", invitations.Show)
		route.Post("/invitations/{token}", invitationacceptances.Store)
		route.Delete("/invitations/{token}", invitationacceptances.Destroy)
	})

	route.Middleware(auth.Authenticate{}, teamctx.Resolve{}).Group(func(route *routing.Router) {
		route.Get("/app", incidents.Index).Name("dashboard")

		route.Get("/chat", conversations.Index)
		route.Get("/chat/{conversation}", conversations.Show).Name("conversations.show")
		route.Post("/chat", conversations.Store).Name("conversations.store")
		route.Post("/chat/{conversation}/messages", messages.Store).
			Middleware(middleware.ThrottlePerMinute(30).WithBucket("chat")).
			Name("messages.store")
		route.Post("/chat/{conversation}/announcements", announcements.Store).Name("announcements.store")
		route.Delete("/messages/{message}", messages.Destroy).Name("messages.destroy")
		route.Post("/messages/{message}/reactions", reactions.Store).Name("reactions.store")

		route.Get("/team", teams.Show)
		route.Put("/team", teams.Update)
		route.Delete("/team", teams.Destroy)
		route.Post("/team/invitations", invitations.Store).
			Middleware(auth.RequireVerifiedEmail{}, middleware.ThrottlePerMinute(10).WithBucket("invitations")).
			Name("invitations.store")
		route.Delete("/team/invitations/{invitation}", invitations.Destroy).Name("invitations.destroy")
		route.Put("/team/members/{member}", members.Update).Name("members.update")
		route.Delete("/team/members/{member}", members.Destroy).Name("members.destroy")

		route.Get("/activity", activity.Index)
		route.Get("/board", board.Index)
		route.Get("/backlog", backlog.Index)
		route.Get("/incidents/create", incidents.Create).Name("incidents.create")
		route.Get("/incidents/export", exports.Show).Name("incidents.export")
		route.Post("/incidents", incidents.Store).Name("incidents.store")
		route.Get("/incidents/{incident}", incidents.Show).Name("incidents.show")
		route.Get("/incidents/{incident}/edit", incidents.Edit).Name("incidents.edit")
		route.Put("/incidents/{incident}", incidents.Update).Name("incidents.update")
		route.Delete("/incidents/{incident}", incidents.Destroy).Name("incidents.destroy")
		route.Post("/incidents/{incident}/comments", comments.Store).
			Middleware(middleware.ThrottlePerMinute(30).WithBucket("comments")).
			Name("comments.store")
		route.Put("/incidents/{incident}/postmortem", postmortems.Update).Name("postmortems.update")
		route.Post("/incidents/{incident}/duplicates", duplicates.Store).Name("duplicates.store")
		route.Delete("/incidents/{incident}/duplicates", duplicates.Destroy).Name("duplicates.destroy")
		route.Post("/incidents/{incident}/status", incidentstatuses.Store).Name("incidentstatuses.store")
		route.Post("/incidents/{incident}/tags", tags.Store).Name("tags.store")
		route.Delete("/incident-tags/{tag}", tags.Destroy).Name("tags.destroy")
		route.Post("/incidents/{incident}/watchers", watchers.Store).Name("watchers.store")
		route.Delete("/incidents/{incident}/watchers", watchers.Destroy).Name("watchers.destroy")
		route.Post("/incidents/{incident}/attachments", attachments.Store).
			Middleware(middleware.ThrottlePerMinute(20).WithBucket("attachments")).
			Name("attachments.store")
		route.Get("/attachments/{attachment}", attachments.Show).Name("attachments.show")
		route.Delete("/attachments/{attachment}", attachments.Destroy).Name("attachments.destroy")
		route.Post("/incidents/{incident}/assignments", incidentassignments.Store).Name("incidentassignments.store")
		route.Delete("/incidents/{incident}/assignments", incidentassignments.Destroy).Name("incidentassignments.destroy")
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
