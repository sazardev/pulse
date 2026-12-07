package feature_test

import (
	"net/url"
	"testing"
	"time"

	"go.laravel.com/mail"
	"go.laravel.com/mailtest"

	"app/database/factories"
	"app/mails"
	"app/models"
	"app/tests"
)

func TestAdminsCanInviteUsers(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User)
	tests.Team(client, admin, models.RoleAdmin)
	emails := mailtest.New(client)

	client.ActingAs(&admin).From("/team").Post("/team/invitations", url.Values{
		"email": {"new@example.com"},
		"role":  {models.RoleMember},
	}).AssertRedirectBack()

	client.AssertDatabaseHas("invitations", map[string]any{"email": "new@example.com", "role": models.RoleMember})
	emails.AssertQueued(func(m mails.TeamInvitation, _ mail.QueuedEmail) bool {
		return m.Role == models.RoleMember
	})
}

func TestInvitationsRequireAValidEmail(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	tests.Team(client, owner, models.RoleOwner)

	client.ActingAs(&owner).From("/team").Post("/team/invitations", url.Values{
		"email": {"not-an-email"},
		"role":  {"owner"},
	}).AssertRedirectBackWithErrors("email", "role")

	client.AssertDatabaseCount("invitations", 0)
}

func TestInvitedUsersCanAcceptTheInvitation(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	team := tests.Team(client, owner, models.RoleOwner)
	invited := client.Create(factories.User, func(user *models.User) {
		user.Email = "invited@example.com"
	})
	invitation := client.Create(factories.Invitation, func(invitation *models.Invitation) {
		invitation.TeamID = team.ID
		invitation.InvitedBy = owner.ID
		invitation.Email = "invited@example.com"
		invitation.Token = "invite-token-123"
	})

	client.ActingAs(&invited).Post("/invitations/invite-token-123", url.Values{}).AssertRedirect("/team")

	client.AssertDatabaseHas("team_members", map[string]any{
		"team_id": team.ID,
		"user_id": invited.ID,
		"role":    models.RoleMember,
	})
	client.AssertDatabaseMissing("invitations", map[string]any{"id": invitation.ID})
}

func TestInvitationRequiresTheInvitedEmail(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	team := tests.Team(client, owner, models.RoleOwner)
	impostor := client.Create(factories.User)
	client.Create(factories.Invitation, func(invitation *models.Invitation) {
		invitation.TeamID = team.ID
		invitation.InvitedBy = owner.ID
		invitation.Email = "someone-else@example.com"
		invitation.Token = "invite-token-456"
	})

	client.ActingAs(&impostor).Post("/invitations/invite-token-456", url.Values{}).AssertStatus(403)

	client.AssertDatabaseCount("team_members", 1)
}

func TestExpiredInvitationsCannotBeAccepted(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	team := tests.Team(client, owner, models.RoleOwner)
	invited := client.Create(factories.User, func(user *models.User) {
		user.Email = "late@example.com"
	})
	client.Create(factories.Invitation, func(invitation *models.Invitation) {
		invitation.TeamID = team.ID
		invitation.InvitedBy = owner.ID
		invitation.Email = "late@example.com"
		invitation.Token = "invite-token-789"
		invitation.ExpiresAt = time.Now().Add(-time.Hour)
	})

	client.ActingAs(&invited).Post("/invitations/invite-token-789", url.Values{}).AssertStatus(410)
}

func TestAdminsCanCancelInvitations(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	team := tests.Team(client, owner, models.RoleOwner)
	invitation := client.Create(factories.Invitation, func(invitation *models.Invitation) {
		invitation.TeamID = team.ID
		invitation.InvitedBy = owner.ID
	})

	client.ActingAs(&owner).From("/team").Delete(client.Route("invitations.destroy", "invitation", invitation.ID)).
		AssertRedirectBack()

	client.AssertDatabaseMissing("invitations", map[string]any{"id": invitation.ID})
}

func TestDuplicateInvitationsAreRejected(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	tests.Team(client, owner, models.RoleOwner)

	client.ActingAs(&owner).From("/team").Post("/team/invitations", url.Values{"email": {"dup@example.com"}, "role": {"member"}}).
		AssertRedirectBack()

	client.ActingAs(&owner).From("/team").
		Post("/team/invitations", url.Values{"email": {"dup@example.com"}, "role": {"member"}}).
		AssertRedirectBackWithErrors("email")
}
