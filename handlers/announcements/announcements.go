package announcements

import (
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/event"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/events"
	"app/models"
	teamctx "app/support/teams"
)

type StoreAnnouncement struct {
	Body string `json:"body"`
}

func (f *StoreAnnouncement) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Body, rule.Required, rule.Max(4000)),
	)
}

func Store(r *web.Request) *web.Response {
	team := teamctx.FromContext(r)

	if err := auth.Authorize(r, models.UpdateTeam(team)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[StoreAnnouncement]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)

	general, err := actions.GeneralConversation(r, team, user.ID)
	if err != nil {
		return web.Fail(err)
	}

	message := models.Message{
		ConversationID: general.ID,
		UserID:         user.ID,
		Body:           form.Body,
		Kind:           models.MessageKindAnnouncement,
	}
	if err := model.Create(r, &message); err != nil {
		return web.Fail(err)
	}

	url := "/chat/" + strconv.FormatInt(general.ID, 10)
	if err := actions.NotifyTeam(r, team.ID, user.ID, "announcement", "Announcement: "+form.Body, url); err != nil {
		return web.Fail(err)
	}

	if err := event.Dispatch(r, events.ChatUpdated{ConversationID: general.ID}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Announcement posted.")

	return web.Back()
}
