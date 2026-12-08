package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/mails"
	"app/models"
	"app/tests"
)

func TestTheStatusPageIsPublic(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	team := tests.Team(client, user, models.RoleOwner)
	incident := tests.Incident(client, team, user)
	incident.Severity = models.SeverityCritical
	incident.Status = models.StatusOpen
	if err := model.Save(client.Context(), &incident); err != nil {
		t.Fatal(err)
	}

	client.Get("/status/"+team.Slug).
		AssertOK().
		AssertInertia("Status/Show").
		AssertProp("state", "outage")
}

func TestTheStatusPageIs404ForUnknownTeams(t *testing.T) {
	client := tests.New(t)

	client.Get("/status/does-not-exist").AssertStatus(404)
}

func TestUsersCanWatchAndUnwatchIncidents(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	team := tests.Team(client, owner, models.RoleOwner)
	incident := tests.Incident(client, team, owner)
	show := client.Route("incidents.show", "incident", incident.ID)

	client.ActingAs(&owner).From(show).Post(client.Route("watchers.store", "incident", incident.ID), url.Values{}).
		AssertRedirectBack()
	client.AssertDatabaseHas("incident_watchers", map[string]any{"incident_id": incident.ID, "user_id": owner.ID})

	client.ActingAs(&owner).From(show).Delete(client.Route("watchers.destroy", "incident", incident.ID)).
		AssertRedirectBack()
	client.AssertDatabaseMissing("incident_watchers", map[string]any{"incident_id": incident.ID, "user_id": owner.ID})
}

func TestWatchersAreEmailedNewComments(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	team := tests.Team(client, owner, models.RoleOwner)
	watcher := client.Create(factories.User)
	tests.Join(client, team, watcher, models.RoleMember)
	incident := tests.Incident(client, team, owner)

	client.Create(factories.IncidentWatcher, func(entry *models.IncidentWatcher) {
		entry.IncidentID = incident.ID
		entry.UserID = watcher.ID
	})

	emails := mailtest.New(client)

	client.ActingAs(&owner).Post(client.Route("comments.store", "incident", incident.ID), url.Values{
		"body": {"We are deploying the fix."},
	}).AssertRedirectToRoute("incidents.show", "incident", incident.ID)

	emails.AssertQueued(func(m mails.IncidentActivity, _ mail.QueuedEmail) bool {
		return m.Summary == "We are deploying the fix."
	})
}

func TestFilesCanBeAttachedToIncidents(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	owner := client.Create(factories.User)
	team := tests.Team(client, owner, models.RoleOwner)
	incident := tests.Incident(client, team, owner)

	client.ActingAs(&owner).
		Upload(client.Route("attachments.store", "incident", incident.ID), nil, webtest.FakeImage("file", "app.png", 64, 64)).
		AssertRedirectToRoute("incidents.show", "incident", incident.ID)

	client.AssertDatabaseHas("attachments", map[string]any{"incident_id": incident.ID, "name": "app.png"})

	attachment, err := model.Query[models.Attachment]().Where("incident_id", "=", incident.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.Disk("public").AssertExists(attachment.Path)

	client.ActingAs(&owner).Get(client.Route("attachments.show", "attachment", attachment.ID)).AssertOK()
}

func TestNonMembersCannotDownloadAttachments(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	owner := client.Create(factories.User)
	team := tests.Team(client, owner, models.RoleOwner)
	incident := tests.Incident(client, team, owner)

	client.ActingAs(&owner).
		Upload(client.Route("attachments.store", "incident", incident.ID), nil, webtest.FakeImage("file", "app.png", 64, 64)).
		AssertRedirectToRoute("incidents.show", "incident", incident.ID)

	attachment, err := model.Query[models.Attachment]().Where("incident_id", "=", incident.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	stranger := client.Create(factories.User)
	tests.Team(client, stranger, models.RoleOwner)

	client.ActingAs(&stranger).Get(client.Route("attachments.show", "attachment", attachment.ID)).AssertStatus(404)
}

func TestTheApiCanCreateIncidents(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	team := tests.Team(client, user, models.RoleOwner)
	tests.APIToken(t, client, user, "api-create-token")

	client.WithToken("api-create-token").PostJSON("/api/incidents", map[string]any{
		"title":       "From the API",
		"description": "Created by a script.",
		"category":    "outage",
		"severity":    "high",
	}).AssertStatus(201).AssertJSONPath("title", "From the API")

	client.AssertDatabaseHas("incidents", map[string]any{"team_id": team.ID, "title": "From the API"})
}

func TestTheApiCannotCreateIncidentsInOtherTeams(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	tests.Team(client, user, models.RoleOwner)
	tests.APIToken(t, client, user, "api-create-token")

	otherOwner := client.Create(factories.User)
	otherTeam := tests.Team(client, otherOwner, models.RoleOwner)

	client.WithToken("api-create-token").PostJSON("/api/incidents", map[string]any{
		"team_id":     otherTeam.ID,
		"title":       "Sneaky",
		"description": "Should not be created.",
		"category":    "general",
		"severity":    "low",
	}).AssertStatus(422)
}

func TestTheApiCanShowAndUpdateIncidents(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	team := tests.Team(client, user, models.RoleOwner)
	incident := tests.Incident(client, team, user)
	tests.APIToken(t, client, user, "api-token")

	client.WithToken("api-token").Get("/api/incidents/"+itoa(incident.ID)).
		AssertOK().
		AssertJSONPath("id", incident.ID)

	client.WithToken("api-token").PostJSON("/api/incidents/"+itoa(incident.ID)+"/status", map[string]any{
		"status": models.StatusAcknowledged,
	}).AssertOK().AssertJSONPath("status", models.StatusAcknowledged)
}

func TestTheApiHidesOtherTeamsIncidents(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	tests.Team(client, user, models.RoleOwner)
	tests.APIToken(t, client, user, "api-token")

	otherOwner := client.Create(factories.User)
	otherTeam := tests.Team(client, otherOwner, models.RoleOwner)
	otherIncident := tests.Incident(client, otherTeam, otherOwner)

	client.WithToken("api-token").Get("/api/incidents/" + itoa(otherIncident.ID)).AssertStatus(404)
}
