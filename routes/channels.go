package routes

import (
	"strconv"

	"go.laravel.com/model"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/models"
)

func Channels(channel *routing.Channels) {
	channel.Private("incidents.{incident}", func(_ *web.Request, _ *models.User) (bool, error) {
		return true, nil
	})

	channel.Private("conversations.{conversation}", func(r *web.Request, user *models.User) (bool, error) {
		conversation, err := model.FromRoute[models.Conversation](r, "conversation")
		if err != nil {
			return false, err
		}

		return models.CanAccessConversation(r, &conversation, user.ID)
	})

	channel.Private("teams.{team}", func(r *web.Request, user *models.User) (bool, error) {
		team, err := model.FromRoute[models.Team](r, "team")
		if err != nil {
			return false, err
		}

		return models.IsTeamMember(r, team.ID, user.ID)
	})

	channel.Private("users.{user}", func(r *web.Request, user *models.User) (bool, error) {
		return r.PathValue("user") == strconv.FormatInt(user.ID, 10), nil
	})
}
