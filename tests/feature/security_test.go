package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// TestCrossTeamIncidentEndpointsAreDenied proves every incident endpoint hides
// another team's incident behind a 404.
func TestCrossTeamIncidentEndpointsAreDenied(t *testing.T) {
	client := tests.New(t)

	victim := client.Create(factories.User)
	victimTeam := tests.Team(client, victim, models.RoleOwner)
	incident := tests.Incident(client, victimTeam, victim)

	attacker := client.Create(factories.User)
	tests.Team(client, attacker, models.RoleOwner)

	id := itoa(incident.ID)
	as := client.ActingAs(&attacker)

	as.Get("/incidents/" + id).AssertStatus(404)
	as.Get("/incidents/" + id + "/edit").AssertStatus(404)
	as.Put("/incidents/"+id, url.Values{"title": {"hacked"}, "description": {"x"}, "category": {"general"}, "severity": {"low"}}).AssertStatus(404)
	as.Delete("/incidents/" + id).AssertStatus(404)
	as.Post("/incidents/"+id+"/comments", url.Values{"body": {"spam"}}).AssertStatus(404)
	as.Post("/incidents/"+id+"/status", url.Values{"status": {"acknowledged"}}).AssertStatus(404)
	as.Post("/incidents/"+id+"/assignments", url.Values{"assignee_id": {itoa(attacker.ID)}}).AssertStatus(404)
	as.Post("/incidents/"+id+"/tags", url.Values{"tag": {"owned"}}).AssertStatus(404)
	as.Post("/incidents/"+id+"/watchers", url.Values{}).AssertStatus(404)
	as.Put("/incidents/"+id+"/postmortem", url.Values{"body": {"owned"}}).AssertStatus(404)
	as.Post("/incidents/"+id+"/duplicates", url.Values{"duplicate_of_id": {itoa(incident.ID)}}).AssertStatus(404)
}

func TestCrossTeamChatEndpointsAreDenied(t *testing.T) {
	client := tests.New(t)

	victim := client.Create(factories.User)
	victimTeam := tests.Team(client, victim, models.RoleOwner)
	conversation := client.Create(factories.Conversation, func(conversation *models.Conversation) {
		conversation.TeamID = victimTeam.ID
		conversation.CreatedBy = victim.ID
	})
	message := client.Create(factories.Message, func(message *models.Message) {
		message.ConversationID = conversation.ID
		message.UserID = victim.ID
	})

	attacker := client.Create(factories.User)
	tests.Team(client, attacker, models.RoleOwner)
	as := client.ActingAs(&attacker)

	as.Get("/chat/" + itoa(conversation.ID)).AssertStatus(404)
	as.Post("/chat/"+itoa(conversation.ID)+"/messages", url.Values{"body": {"spam"}}).AssertStatus(404)
	as.Post("/messages/"+itoa(message.ID)+"/reactions", url.Values{"emoji": {"like"}}).AssertStatus(404)
	as.Delete("/messages/" + itoa(message.ID)).AssertStatus(403)
}

func TestPasswordPolicyIsEnforced(t *testing.T) {
	client := tests.New(t)

	client.From("/register").Post("/register", url.Values{
		"name":                  {"Weak Password"},
		"email":                 {"weak@example.com"},
		"password":              {"passwordonly"},
		"password_confirmation": {"passwordonly"},
	}).AssertRedirectBackWithErrors("password")

	client.AssertDatabaseMissing("users", map[string]any{"email": "weak@example.com"})
}

func TestTheApiIsRateLimited(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	tests.Team(client, user, models.RoleOwner)
	tests.APIToken(t, client, user, "rate-limited-token")

	for range 60 {
		client.WithToken("rate-limited-token").Get("/api/incidents").AssertOK()
	}

	client.WithToken("rate-limited-token").Get("/api/incidents").AssertStatus(429)
}

func TestRevokedApiTokensAreRejected(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	token := tests.APIToken(t, client, user, "revoked-token")

	client.WithToken("revoked-token").Get("/api/incidents").AssertOK()

	if err := model.Delete(client.Context(), &token); err != nil {
		t.Fatal(err)
	}

	client.WithToken("revoked-token").Get("/api/incidents").AssertStatus(401)
}
