package feature_test

import (
	"net/url"
	"strconv"
	"testing"
	"time"

	"go.laravel.com/broadcast"
	"go.laravel.com/broadcasttest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"

	"app/database/factories"
	"app/events"
	"app/jobs"
	"app/models"
	"app/tests"
)

func TestUsersCanReportAnIncident(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	team := tests.Team(client, user, models.RoleMember)
	queued := queuetest.New(client)

	client.ActingAs(&user).Post("/incidents", url.Values{
		"title":       {"Checkout API down"},
		"description": {"All payment requests fail with 500."},
		"category":    {"outage"},
		"severity":    {models.SeverityCritical},
	}).AssertRedirectContains("/incidents/")

	client.AssertDatabaseHas("incidents", map[string]any{
		"user_id": user.ID,
		"team_id": team.ID,
		"title":   "Checkout API down",
	})
	client.AssertDatabaseHas("activities", map[string]any{"action": "created"})

	queued.AssertPushed(func(job queuetest.Job[jobs.NotifyOnCall]) bool {
		return job.Job.IncidentID > 0
	})
}

func TestReportingAnIncidentValidatesItsInput(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	tests.Team(client, user, models.RoleMember)

	client.ActingAs(&user).From("/incidents/create").Post("/incidents", url.Values{}).
		AssertRedirectBackWithErrors("title", "description", "severity")

	client.AssertDatabaseCount("incidents", 0)
}

func TestGuestsCannotReportIncidents(t *testing.T) {
	client := tests.New(t)

	client.Post("/incidents", url.Values{"title": {"Nope"}}).AssertRedirect("/login")
}

func TestNonMembersCannotViewIncidents(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	team := tests.Team(client, owner, models.RoleOwner)
	incident := tests.Incident(client, team, owner)

	stranger := client.Create(factories.User)
	tests.Team(client, stranger, models.RoleOwner)

	client.ActingAs(&stranger).Get(client.Route("incidents.show", "incident", incident.ID)).AssertStatus(404)
}

func TestMembersCannotEditOthersIncidents(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	team := tests.Team(client, owner, models.RoleOwner)
	incident := tests.Incident(client, team, owner)

	member := client.Create(factories.User)
	tests.Join(client, team, member, models.RoleMember)

	client.ActingAs(&member).Get(client.Route("incidents.edit", "incident", incident.ID)).AssertStatus(403)
}

func TestAdminsCanEditAnyIncidentInTheirTeam(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	team := tests.Team(client, owner, models.RoleOwner)
	incident := tests.Incident(client, team, owner)

	admin := client.Create(factories.User)
	tests.Join(client, team, admin, models.RoleAdmin)

	client.ActingAs(&admin).Get(client.Route("incidents.edit", "incident", incident.ID)).AssertOK()
}

func TestOwnersCanUpdateTheirIncident(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	team := tests.Team(client, owner, models.RoleOwner)
	incident := tests.Incident(client, team, owner)

	client.ActingAs(&owner).Put(client.Route("incidents.update", "incident", incident.ID), url.Values{
		"title":       {"Updated title"},
		"description": {"Updated description"},
		"category":    {"security"},
		"severity":    {models.SeverityHigh},
	}).AssertRedirectToRoute("incidents.show", "incident", incident.ID)

	client.AssertDatabaseHas("incidents", map[string]any{
		"id":       incident.ID,
		"title":    "Updated title",
		"severity": models.SeverityHigh,
	})
}

func TestUsersCanCommentOnIncidents(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	team := tests.Team(client, owner, models.RoleOwner)
	incident := tests.Incident(client, team, owner)

	member := client.Create(factories.User)
	tests.Join(client, team, member, models.RoleMember)

	client.ActingAs(&member).Post(client.Route("comments.store", "incident", incident.ID), url.Values{
		"body": {"We are rolling back the deploy."},
	}).AssertRedirectToRoute("incidents.show", "incident", incident.ID)

	client.AssertDatabaseHas("comments", map[string]any{
		"incident_id": incident.ID,
		"user_id":     member.ID,
		"body":        "We are rolling back the deploy.",
	})
	client.AssertDatabaseHas("user_notifications", map[string]any{"user_id": owner.ID})
}

func TestIncidentStatusFollowsItsTransitions(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	team := tests.Team(client, owner, models.RoleOwner)
	incident := tests.Incident(client, team, owner)

	status := client.Route("incidentstatuses.store", "incident", incident.ID)

	client.ActingAs(&owner).Post(status, url.Values{"status": {models.StatusAcknowledged}}).
		AssertRedirectToRoute("incidents.show", "incident", incident.ID)
	client.AssertDatabaseHas("incidents", map[string]any{"id": incident.ID, "status": models.StatusAcknowledged})

	client.ActingAs(&owner).From(client.Route("incidents.show", "incident", incident.ID)).
		Post(status, url.Values{"status": {models.StatusClosed}}).
		AssertRedirectBackWithErrors("status")
}

func TestStatusChangesBroadcastOnlyOnPrivateChannels(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	team := tests.Team(client, owner, models.RoleOwner)
	incident := tests.Incident(client, team, owner)
	broadcasts := broadcasttest.New(client)

	client.ActingAs(&owner).Post(
		client.Route("incidentstatuses.store", "incident", incident.ID),
		url.Values{"status": {models.StatusAcknowledged}},
	).AssertRedirectToRoute("incidents.show", "incident", incident.ID)

	broadcasts.AssertBroadcastedTimes[events.IncidentUpdated](1)
	broadcasts.AssertBroadcasted(func(_ events.IncidentUpdated, b broadcasttest.Broadcast) bool {
		for _, channel := range b.Channels {
			if channel.Kind() == broadcast.PublicChannel {
				return false
			}
		}

		return true
	})
}

func TestIncidentsCanBeAssignedToTeamMembers(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	team := tests.Team(client, owner, models.RoleOwner)
	incident := tests.Incident(client, team, owner)
	member := client.Create(factories.User)
	tests.Join(client, team, member, models.RoleMember)

	client.ActingAs(&owner).Post(
		client.Route("incidentassignments.store", "incident", incident.ID),
		url.Values{"assignee_id": {itoa(member.ID)}},
	).AssertRedirectToRoute("incidents.show", "incident", incident.ID)

	client.AssertDatabaseHas("incidents", map[string]any{"id": incident.ID, "assignee_id": member.ID})
	client.AssertDatabaseHas("user_notifications", map[string]any{"user_id": member.ID, "type": "assignment"})
}

func TestIncidentsCannotBeAssignedToOutsiders(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	team := tests.Team(client, owner, models.RoleOwner)
	incident := tests.Incident(client, team, owner)
	outsider := client.Create(factories.User)

	client.ActingAs(&owner).From(client.Route("incidents.show", "incident", incident.ID)).
		Post(client.Route("incidentassignments.store", "incident", incident.ID),
			url.Values{"assignee_id": {itoa(outsider.ID)}}).
		AssertRedirectBackWithErrors("assignee_id")
}

func TestTheIncidentApiRequiresAToken(t *testing.T) {
	client := tests.New(t)

	client.Get("/api/incidents").AssertStatus(401)
}

func TestTheIncidentApiListsOnlyTheUsersTeams(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	team := tests.Team(client, user, models.RoleOwner)
	tests.APIToken(t, client, user, "pulse-test-token")

	tests.Incident(client, team, user)

	otherOwner := client.Create(factories.User)
	otherTeam := tests.Team(client, otherOwner, models.RoleOwner)
	tests.Incident(client, otherTeam, otherOwner)

	client.WithToken("pulse-test-token").Get("/api/incidents").AssertOK().
		AssertJSONCount("data", 1).
		AssertJSONPath("data.0.team_id", team.ID)
}

func TestTheIncidentApiFiltersBySeverity(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	team := tests.Team(client, user, models.RoleOwner)
	tests.APIToken(t, client, user, "pulse-test-token")

	critical := tests.Incident(client, team, user)
	critical.Severity = models.SeverityCritical
	if err := model.Save(client.Context(), &critical); err != nil {
		t.Fatal(err)
	}
	tests.Incident(client, team, user)

	client.WithToken("pulse-test-token").Get("/api/incidents?severity=critical").AssertOK().
		AssertJSONCount("data", 1).
		AssertJSONPath("data.0.severity", models.SeverityCritical)
}

func TestEscalatingAnIncidentRaisesItsSeverity(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	team := tests.Team(client, user, models.RoleOwner)
	incident := tests.Incident(client, team, user)
	incident.Severity = models.SeverityHigh
	incident.Status = models.StatusOpen
	if err := model.Save(client.Context(), &incident); err != nil {
		t.Fatal(err)
	}

	client.Attempt(jobs.EscalateIncident{IncidentID: incident.ID}).AssertSucceeded()

	updated, err := model.Find[models.Incident](client.Context(), incident.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Severity != models.SeverityCritical {
		t.Errorf("expected severity critical, got %s", updated.Severity)
	}
}

func TestAcknowledgedIncidentsAreNotEscalated(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	team := tests.Team(client, user, models.RoleOwner)
	incident := tests.Incident(client, team, user)
	incident.Severity = models.SeverityMedium
	incident.Status = models.StatusAcknowledged
	if err := model.Save(client.Context(), &incident); err != nil {
		t.Fatal(err)
	}

	client.Attempt(jobs.EscalateIncident{IncidentID: incident.ID}).AssertSucceeded()

	updated, err := model.Find[models.Incident](client.Context(), incident.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Severity != models.SeverityMedium {
		t.Errorf("expected severity medium to be unchanged, got %s", updated.Severity)
	}
}

func itoa(id int64) string {
	return strconv.FormatInt(id, 10)
}

func TestChangingSeverityRecomputesTheSLA(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	team := tests.Team(client, owner, models.RoleOwner)
	incident := tests.Incident(client, team, owner)

	client.ActingAs(&owner).Put(client.Route("incidents.update", "incident", incident.ID), url.Values{
		"title":       {"SLA check"},
		"description": {"Changing severity should move the deadline."},
		"category":    {"outage"},
		"severity":    {models.SeverityCritical},
	}).AssertRedirectToRoute("incidents.show", "incident", incident.ID)

	updated, err := model.Find[models.Incident](client.Context(), incident.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.SLADueAt == nil || updated.SLADueAt.Before(time.Now().Add(3*time.Hour)) {
		t.Errorf("expected a ~4h SLA deadline for a critical incident, got %v", updated.SLADueAt)
	}
}

func TestStatusChangesNotifyTheTeam(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	team := tests.Team(client, owner, models.RoleOwner)
	member := client.Create(factories.User)
	tests.Join(client, team, member, models.RoleMember)
	incident := tests.Incident(client, team, owner)

	client.ActingAs(&owner).Post(
		client.Route("incidentstatuses.store", "incident", incident.ID),
		url.Values{"status": {models.StatusAcknowledged}},
	).AssertRedirectToRoute("incidents.show", "incident", incident.ID)

	client.AssertDatabaseHas("user_notifications", map[string]any{"user_id": member.ID, "type": "status"})
}
