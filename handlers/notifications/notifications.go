package notifications

import (
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	notifications, err := model.Query[models.UserNotification]().
		Where("user_id", "=", user.ID).
		Latest("created_at").
		Limit(50).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Notifications/Index", inertia.Props{
		"notifications": notifications,
	})
}

// Update marks every notification of the current user as read.
func Update(r *web.Request) *web.Response {
	now := date.Now(r)

	_, err := db.Table("user_notifications").
		Where("user_id", "=", models.CurrentUser(r).ID).
		WhereNull("read_at").
		Update(r, db.Values{"read_at": now})
	if err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

// Destroy marks one notification as read.
func Destroy(r *web.Request) *web.Response {
	notification, err := model.FromRoute[models.UserNotification](r, "notification")
	if err != nil {
		return web.Fail(err)
	}
	if notification.UserID != models.CurrentUser(r).ID {
		return web.Abort(404)
	}

	if notification.ReadAt == nil {
		now := date.Now(r)
		notification.ReadAt = &now
		if err := model.Save(r, &notification); err != nil {
			return web.Fail(err)
		}
	}

	return web.Back()
}
