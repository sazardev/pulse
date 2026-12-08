package watchers

import (
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// Store subscribes the current user to an incident.
func Store(r *web.Request) *web.Response {
	incident, err := model.FromRoute[models.Incident](r, "incident")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ViewIncident(&incident)); err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)

	_, err = model.Query[models.IncidentWatcher]().
		Where("incident_id", "=", incident.ID).
		Where("user_id", "=", user.ID).
		First(r)
	if err != nil {
		if !db.IsNotFound(err) {
			return web.Fail(err)
		}

		watcher := models.IncidentWatcher{IncidentID: incident.ID, UserID: user.ID}
		if err := model.Create(r, &watcher); err != nil && !db.IsUniqueViolation(err) {
			return web.Fail(err)
		}

		if err := actions.RecordActivity(r, &incident, user.ID, "watched", "started watching the incident"); err != nil {
			return web.Fail(err)
		}
	}

	inertia.Flash(r, "status", "You're watching this incident.")

	return web.Back()
}

// Destroy unsubscribes the current user from an incident.
func Destroy(r *web.Request) *web.Response {
	incident, err := model.FromRoute[models.Incident](r, "incident")
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)

	watcher, err := model.Query[models.IncidentWatcher]().
		Where("incident_id", "=", incident.ID).
		Where("user_id", "=", user.ID).
		First(r)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Back()
		}

		return web.Fail(err)
	}

	if err := model.Delete(r, &watcher); err != nil {
		return web.Fail(err)
	}

	if err := actions.RecordActivity(r, &incident, user.ID, "unwatched", "stopped watching the incident"); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "You stopped watching this incident.")

	return web.Back()
}
