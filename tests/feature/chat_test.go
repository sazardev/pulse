package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/broadcast"
	"go.laravel.com/broadcasttest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/events"
	"app/models"
	"app/tests"
)

func TestTeamMembersCanUseTheGeneralChat(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	team := tests.Team(client, user, models.RoleOwner)
	conversation := client.Create(factories.Conversation, func(conversation *models.Conversation) {
		conversation.TeamID = team.ID
		conversation.CreatedBy = user.ID
	})

	client.ActingAs(&user).Get("/chat").AssertRedirectContains("/chat/")

	client.ActingAs(&user).Post(
		client.Route("messages.store", "conversation", conversation.ID),
		url.Values{"body": {"Hello team"}},
	).AssertRedirectToRoute("conversations.show", "conversation", conversation.ID)

	client.AssertDatabaseHas("messages", map[string]any{"conversation_id": conversation.ID, "body": "Hello team"})
}

func TestPrivateConversationsAreHiddenFromOtherMembers(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	team := tests.Team(client, owner, models.RoleOwner)
	participant := client.Create(factories.User)
	tests.Join(client, team, participant, models.RoleMember)
	outsider := client.Create(factories.User)
	tests.Join(client, team, outsider, models.RoleMember)

	client.ActingAs(&owner).Post("/chat", url.Values{"member_id": {itoa(participant.ID)}})
	conversation, err := model.Query[models.Conversation]().Where("type", "=", models.ConversationPrivate).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&participant).Get(client.Route("conversations.show", "conversation", conversation.ID)).AssertOK().AssertInertia("Chat/Show")
	client.ActingAs(&outsider).Get(client.Route("conversations.show", "conversation", conversation.ID)).AssertStatus(404)
}

func TestMessagesNotifyMentionedMembers(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User, func(user *models.User) { user.Username = new("boss") })
	team := tests.Team(client, owner, models.RoleOwner)
	member := client.Create(factories.User, func(user *models.User) { user.Username = new("ada") })
	tests.Join(client, team, member, models.RoleMember)
	conversation := client.Create(factories.Conversation, func(conversation *models.Conversation) {
		conversation.TeamID = team.ID
		conversation.CreatedBy = owner.ID
	})

	client.ActingAs(&member).Post(
		client.Route("messages.store", "conversation", conversation.ID),
		url.Values{"body": {"@Boss can you check this?"}},
	).AssertRedirectToRoute("conversations.show", "conversation", conversation.ID)

	client.AssertDatabaseHas("user_notifications", map[string]any{"user_id": owner.ID, "type": "mention"})
}

func TestReactionsToggle(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	team := tests.Team(client, user, models.RoleOwner)
	conversation := client.Create(factories.Conversation, func(conversation *models.Conversation) {
		conversation.TeamID = team.ID
		conversation.CreatedBy = user.ID
	})
	message := client.Create(factories.Message, func(message *models.Message) {
		message.ConversationID = conversation.ID
		message.UserID = user.ID
	})

	route := client.Route("reactions.store", "message", message.ID)

	client.ActingAs(&user).From("/chat").Post(route, url.Values{"emoji": {"like"}}).AssertRedirectBack()
	client.AssertDatabaseHas("message_reactions", map[string]any{"message_id": message.ID, "user_id": user.ID, "emoji": "like"})

	client.ActingAs(&user).From("/chat").Post(route, url.Values{"emoji": {"like"}}).AssertRedirectBack()
	client.AssertDatabaseMissing("message_reactions", map[string]any{"message_id": message.ID, "user_id": user.ID, "emoji": "like"})
}

func TestOnlyAdminsCanPostAnnouncements(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	team := tests.Team(client, owner, models.RoleOwner)
	conversation := client.Create(factories.Conversation, func(conversation *models.Conversation) {
		conversation.TeamID = team.ID
		conversation.CreatedBy = owner.ID
	})
	member := client.Create(factories.User)
	tests.Join(client, team, member, models.RoleMember)

	route := client.Route("announcements.store", "conversation", conversation.ID)

	client.ActingAs(&member).Post(route, url.Values{"body": {"Free pizza"}}).AssertStatus(403)

	client.ActingAs(&owner).From("/chat").Post(route, url.Values{"body": {"Deploy freeze this week"}}).AssertRedirectBack()

	client.AssertDatabaseHas("messages", map[string]any{"conversation_id": conversation.ID, "kind": models.MessageKindAnnouncement, "body": "Deploy freeze this week"})
	client.AssertDatabaseHas("user_notifications", map[string]any{"user_id": member.ID, "type": "announcement"})
}

func TestMessagesCanBeDeletedByTheirAuthor(t *testing.T) {
	client := tests.New(t)
	author := client.Create(factories.User)
	team := tests.Team(client, author, models.RoleOwner)
	conversation := client.Create(factories.Conversation, func(conversation *models.Conversation) {
		conversation.TeamID = team.ID
		conversation.CreatedBy = author.ID
	})
	message := client.Create(factories.Message, func(message *models.Message) {
		message.ConversationID = conversation.ID
		message.UserID = author.ID
	})
	other := client.Create(factories.User)
	tests.Join(client, team, other, models.RoleMember)

	client.ActingAs(&other).Delete(client.Route("messages.destroy", "message", message.ID)).AssertStatus(403)

	client.ActingAs(&author).Delete(client.Route("messages.destroy", "message", message.ID)).
		AssertRedirectToRoute("conversations.show", "conversation", conversation.ID)

	client.AssertDatabaseMissing("messages", map[string]any{"id": message.ID})
}

func TestChatUpdatesAreBroadcastOnPrivateChannels(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	team := tests.Team(client, user, models.RoleOwner)
	conversation := client.Create(factories.Conversation, func(conversation *models.Conversation) {
		conversation.TeamID = team.ID
		conversation.CreatedBy = user.ID
	})
	broadcasts := broadcasttest.New(client)

	client.ActingAs(&user).Post(
		client.Route("messages.store", "conversation", conversation.ID),
		url.Values{"body": {"Live update"}},
	).AssertRedirectToRoute("conversations.show", "conversation", conversation.ID)

	broadcasts.AssertBroadcasted(func(_ events.ChatUpdated, b broadcasttest.Broadcast) bool {
		for _, channel := range b.Channels {
			if channel.Kind() == broadcast.PublicChannel {
				return false
			}
		}

		return true
	})
}

func TestAnnouncementsOnlyGoToTheGeneralChat(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	team := tests.Team(client, owner, models.RoleOwner)
	private := client.Create(factories.Conversation, func(conversation *models.Conversation) {
		conversation.TeamID = team.ID
		conversation.CreatedBy = owner.ID
		conversation.Type = models.ConversationPrivate
	})

	client.ActingAs(&owner).Post(
		client.Route("announcements.store", "conversation", private.ID),
		url.Values{"body": {"Sneaky announcement"}},
	).AssertStatus(404)

	client.AssertDatabaseMissing("messages", map[string]any{"body": "Sneaky announcement"})
}

func TestRepliesNotifyTheParentAuthor(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	team := tests.Team(client, owner, models.RoleOwner)
	member := client.Create(factories.User)
	tests.Join(client, team, member, models.RoleMember)
	conversation := client.Create(factories.Conversation, func(conversation *models.Conversation) {
		conversation.TeamID = team.ID
		conversation.CreatedBy = owner.ID
	})
	parent := client.Create(factories.Message, func(message *models.Message) {
		message.ConversationID = conversation.ID
		message.UserID = member.ID
	})

	client.ActingAs(&owner).Post(
		client.Route("messages.store", "conversation", conversation.ID),
		url.Values{"body": {"On it"}, "parent_id": {itoa(parent.ID)}},
	).AssertRedirectToRoute("conversations.show", "conversation", conversation.ID)

	client.AssertDatabaseHas("user_notifications", map[string]any{"user_id": member.ID, "type": "reply"})
}
