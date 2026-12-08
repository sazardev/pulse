package conversations

import (
	"context"
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/head"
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

type StoreConversation struct {
	MemberID int64  `json:"member_id"`
	Name     string `json:"name"`
}

func (f *StoreConversation) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.MemberID, rule.Required),
		rule.Field(&f.Name, rule.Max(60)),
	)
}

// Index sends the user to their team's general chat.
func Index(r *web.Request) *web.Response {
	team := teamctx.FromContext(r)

	general, err := actions.GeneralConversation(r, team, models.CurrentUser(r).ID)
	if err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/chat/" + strconv.FormatInt(general.ID, 10))
}

func Show(r *web.Request) *web.Response {
	conversation, err := model.FromRoute[models.Conversation](r, "conversation")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ViewConversation(&conversation)); err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	head.Merge(r, head.Head{Title: "Chat"})
	if err := markRead(r, conversation.ID, user.ID); err != nil {
		return web.Fail(err)
	}

	messages, err := model.Query[models.Message]().
		Where("conversation_id", "=", conversation.ID).
		With("user").
		With("parent").
		With("reactions").
		Latest("id").
		Limit(100).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	for i, j := 0, len(messages)-1; i < j; i, j = i+1, j-1 {
		messages[i], messages[j] = messages[j], messages[i]
	}

	conversations, err := listFor(r, conversation.TeamID, user.ID)
	if err != nil {
		return web.Fail(err)
	}

	members, err := model.Query[models.TeamMember]().
		Where("team_id", "=", conversation.TeamID).
		With("user").
		Oldest("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	unread := map[int64]int{}
	for _, item := range conversations {
		count, err := unreadCount(r, item.ID, user.ID)
		if err != nil {
			return web.Fail(err)
		}
		unread[item.ID] = count
	}

	role, _, err := models.MemberRole(r, conversation.TeamID, user.ID)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Chat/Show", inertia.Props{
		"conversation":  conversation,
		"messages":      inertia.Live(messages, events.ChatUpdated{ConversationID: conversation.ID}),
		"conversations": inertia.Live(conversations, events.ChatUpdated{ConversationID: conversation.ID}),
		"unreadCounts":  inertia.Live(unread, events.ChatUpdated{ConversationID: conversation.ID}),
		"members":       members,
		"canAnnounce":   role == models.RoleOwner || role == models.RoleAdmin,
		"reactions":     models.ReactionKeys,
		"currentUserId": user.ID,
	})
}

func Store(r *web.Request) *web.Response {
	team := teamctx.FromContext(r)
	user := models.CurrentUser(r)

	form, err := r.Validate[StoreConversation]()
	if err != nil {
		return web.Fail(err)
	}
	if form.MemberID == user.ID {
		return web.Invalid("member_id", "Choose someone else to chat with.")
	}

	isMember, err := models.IsTeamMember(r, team.ID, form.MemberID)
	if err != nil {
		return web.Fail(err)
	}
	if !isMember {
		return web.Invalid("member_id", "That person isn't in this team.")
	}

	conversation := models.Conversation{
		TeamID:    team.ID,
		CreatedBy: user.ID,
		Type:      models.ConversationPrivate,
	}
	if form.Name != "" {
		conversation.Name = &form.Name
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Create(ctx, &conversation); err != nil {
			return err
		}

		for _, memberID := range []int64{user.ID, form.MemberID} {
			member := models.ConversationMember{ConversationID: conversation.ID, UserID: memberID}
			if err := model.Create(ctx, &member); err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/chat/" + strconv.FormatInt(conversation.ID, 10))
}

func unreadCount(r *web.Request, conversationID, userID int64) (int, error) {
	query := model.Query[models.Message]().
		Where("conversation_id", "=", conversationID).
		Where("user_id", "!=", userID)

	member, err := model.Query[models.ConversationMember]().
		Where("conversation_id", "=", conversationID).
		Where("user_id", "=", userID).
		First(r)
	if err != nil && !db.IsNotFound(err) {
		return 0, err
	}
	if err == nil && member.LastReadAt != nil {
		query = query.Where("created_at", ">", *member.LastReadAt)
	}

	return query.Count(r)
}

func markRead(r *web.Request, conversationID, userID int64) error {
	now := date.Now(r)

	member, err := model.Query[models.ConversationMember]().
		Where("conversation_id", "=", conversationID).
		Where("user_id", "=", userID).
		First(r)
	if err != nil {
		if !db.IsNotFound(err) {
			return err
		}

		member = models.ConversationMember{ConversationID: conversationID, UserID: userID, LastReadAt: &now}
		if err := model.Create(r, &member); err != nil && !db.IsUniqueViolation(err) {
			return err
		}

		return nil
	}

	member.LastReadAt = &now

	return model.Save(r, &member)
}

func listFor(r *web.Request, teamID, userID int64) ([]models.Conversation, error) {
	general, err := model.Query[models.Conversation]().
		Where("team_id", "=", teamID).
		Where("type", "=", models.ConversationGeneral).
		Oldest("id").
		Get(r)
	if err != nil {
		return nil, err
	}

	privateIDs, err := model.Query[models.ConversationMember]().
		Where("user_id", "=", userID).
		Pluck[int64](r, "conversation_id")
	if err != nil {
		return nil, err
	}

	if len(privateIDs) == 0 {
		return general, nil
	}

	privateChats, err := model.Query[models.Conversation]().
		WhereIn("id", privateIDs).
		Where("team_id", "=", teamID).
		Where("type", "=", models.ConversationPrivate).
		With("members").
		Oldest("id").
		Get(r)
	if err != nil {
		return nil, err
	}

	return append(general, privateChats...), nil
}
