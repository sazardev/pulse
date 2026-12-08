package messages

import (
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/event"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/events"
	"app/models"
)

type StoreMessage struct {
	Body     string `json:"body"`
	ParentID *int64 `json:"parent_id"`
}

func (f *StoreMessage) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Body, rule.Required, rule.Max(4000)),
	)
}

func Store(r *web.Request) *web.Response {
	conversation, err := model.FromRoute[models.Conversation](r, "conversation")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.PostInConversation(&conversation)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[StoreMessage]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	message := models.Message{
		ConversationID: conversation.ID,
		UserID:         user.ID,
		Body:           form.Body,
		Kind:           models.MessageKindMessage,
	}

	var parent *models.Message
	if form.ParentID != nil {
		found, err := model.Query[models.Message]().
			Where("id", "=", *form.ParentID).
			Where("conversation_id", "=", conversation.ID).
			First(r)
		if err != nil {
			return web.Invalid("parent_id", "The message you're replying to doesn't exist here.")
		}
		parent = &found
		message.ParentID = &parent.ID
	}

	if err := model.Create(r, &message); err != nil {
		return web.Fail(err)
	}

	url := "/chat/" + strconv.FormatInt(conversation.ID, 10)
	mentions := actions.ExtractMentions(form.Body)
	if err := actions.NotifyMentions(r, conversation.TeamID, user.ID, mentions, user.Name+" mentioned you in the chat", url); err != nil {
		return web.Fail(err)
	}

	if parent != nil && parent.UserID != user.ID {
		reply := models.UserNotification{
			UserID:  parent.UserID,
			Type:    "reply",
			Message: user.Name + " replied to your message",
			URL:     &url,
		}
		if err := model.Create(r, &reply); err != nil {
			return web.Fail(err)
		}
	}

	if err := event.Dispatch(r, events.ChatUpdated{ConversationID: conversation.ID}); err != nil {
		return web.Fail(err)
	}

	return web.Redirect(url)
}

func Destroy(r *web.Request) *web.Response {
	message, err := model.FromRoute[models.Message](r, "message")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.DeleteMessage(&message)); err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &message); err != nil {
		return web.Fail(err)
	}

	if err := event.Dispatch(r, events.ChatUpdated{ConversationID: message.ConversationID}); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/chat/" + strconv.FormatInt(message.ConversationID, 10))
}
