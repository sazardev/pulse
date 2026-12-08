package reactions

import (
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/events"
	"app/models"
)

type StoreReaction struct {
	Emoji string `json:"emoji"`
}

func (f *StoreReaction) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Emoji, rule.Required, rule.In(models.ReactionKeys...)),
	)
}

// Store toggles the current user's reaction on a message.
func Store(r *web.Request) *web.Response {
	message, err := model.FromRoute[models.Message](r, "message")
	if err != nil {
		return web.Fail(err)
	}

	conversation, err := model.Find[models.Conversation](r, message.ConversationID)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ViewConversation(&conversation)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[StoreReaction]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)

	existing, err := model.Query[models.MessageReaction]().
		Where("message_id", "=", message.ID).
		Where("user_id", "=", user.ID).
		Where("emoji", "=", form.Emoji).
		First(r)
	if err != nil {
		if !db.IsNotFound(err) {
			return web.Fail(err)
		}

		reaction := models.MessageReaction{MessageID: message.ID, UserID: user.ID, Emoji: form.Emoji}
		if err := model.Create(r, &reaction); err != nil && !db.IsUniqueViolation(err) {
			return web.Fail(err)
		}
	} else if err := model.Delete(r, &existing); err != nil {
		return web.Fail(err)
	}

	if err := event.Dispatch(r, events.ChatUpdated{ConversationID: conversation.ID}); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
