package routes

import (
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/models"
)

func Channels(channel *routing.Channels) {
	channel.Private("incidents.{incident}", func(_ *web.Request, _ *models.User) (bool, error) {
		return true, nil
	})
}
