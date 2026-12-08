package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestIncidentsCanBeTagged(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	team := tests.Team(client, owner, models.RoleOwner)
	incident := tests.Incident(client, team, owner)
	show := client.Route("incidents.show", "incident", incident.ID)

	client.ActingAs(&owner).From(show).
		Post(client.Route("tags.store", "incident", incident.ID), url.Values{"tag": {"Backend"}}).
		AssertRedirectToRoute("incidents.show", "incident", incident.ID)
	client.AssertDatabaseHas("incident_tags", map[string]any{"incident_id": incident.ID, "tag": "backend"})

	client.ActingAs(&owner).Post(client.Route("tags.store", "incident", incident.ID), url.Values{"tag": {"backend"}}).
		AssertRedirectToRoute("incidents.show", "incident", incident.ID)
	client.AssertDatabaseCount("incident_tags", 1)

	tag, err := model.Query[models.IncidentTag]().Where("incident_id", "=", incident.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&owner).From(show).Delete(client.Route("tags.destroy", "tag", tag.ID)).AssertRedirectToRoute("incidents.show", "incident", incident.ID)
	client.AssertDatabaseMissing("incident_tags", map[string]any{"id": tag.ID})
}

func TestTagsAreValidated(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	team := tests.Team(client, owner, models.RoleOwner)
	incident := tests.Incident(client, team, owner)

	client.ActingAs(&owner).
		From(client.Route("incidents.show", "incident", incident.ID)).
		Post(client.Route("tags.store", "incident", incident.ID), url.Values{"tag": {"not a tag!"}}).
		AssertRedirectBackWithErrors("tag")
}

func TestIncidentsCanBeFilteredByTag(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	team := tests.Team(client, owner, models.RoleOwner)
	tagged := tests.Incident(client, team, owner)
	tests.Incident(client, team, owner)

	client.Create(factories.IncidentTag, func(tag *models.IncidentTag) {
		tag.IncidentID = tagged.ID
		tag.Tag = "backend"
	})

	client.ActingAs(&owner).Get("/app?tag=backend").AssertOK().
		AssertInertia("Incidents/Index").
		AssertProp("incidents.total", 1)
}

func TestTheBoardGroupsIncidentsByStatus(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	team := tests.Team(client, owner, models.RoleOwner)
	tests.Incident(client, team, owner)

	client.ActingAs(&owner).Get("/board").AssertOK().AssertInertia("Board/Index").
		AssertProp("columns.0.status", models.StatusOpen)
}

func TestTheBacklogSortsBySeverity(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	team := tests.Team(client, owner, models.RoleOwner)

	low := tests.Incident(client, team, owner)
	low.Severity = models.SeverityLow
	if err := model.Save(client.Context(), &low); err != nil {
		t.Fatal(err)
	}
	critical := tests.Incident(client, team, owner)
	critical.Severity = models.SeverityCritical
	if err := model.Save(client.Context(), &critical); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&owner).Get("/backlog").AssertOK().AssertInertia("Backlog/Index").
		AssertProp("incidents.0.id", critical.ID).
		AssertProp("incidents.1.id", low.ID)
}

func TestIncidentsCanBeExportedAsCsv(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	team := tests.Team(client, owner, models.RoleOwner)
	incident := tests.Incident(client, team, owner)
	incident.Title = "Export me"
	if err := model.Save(client.Context(), &incident); err != nil {
		t.Fatal(err)
	}

	otherOwner := client.Create(factories.User)
	otherTeam := tests.Team(client, otherOwner, models.RoleOwner)
	tests.Incident(client, otherTeam, otherOwner)

	client.ActingAs(&owner).Get("/incidents/export").AssertOK().
		AssertDownload("incidents.csv").
		AssertSee("Export me").
		AssertDontSee("INC-0002")
}

func TestOwnersCanWriteAPostmortem(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	team := tests.Team(client, owner, models.RoleOwner)
	incident := tests.Incident(client, team, owner)

	client.ActingAs(&owner).Put(client.Route("postmortems.update", "incident", incident.ID), url.Values{
		"body": {"Root cause: a bad deploy. We will add a canary step."},
	}).AssertRedirectToRoute("incidents.show", "incident", incident.ID)

	updated, err := model.Find[models.Incident](client.Context(), incident.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Postmortem == nil || *updated.Postmortem == "" {
		t.Error("expected the postmortem to be stored")
	}
	client.AssertDatabaseHas("activities", map[string]any{"incident_id": incident.ID, "action": "postmortem"})
}

func TestMembersCannotWriteAPostmortem(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	team := tests.Team(client, owner, models.RoleOwner)
	incident := tests.Incident(client, team, owner)
	member := client.Create(factories.User)
	tests.Join(client, team, member, models.RoleMember)

	client.ActingAs(&member).Put(client.Route("postmortems.update", "incident", incident.ID), url.Values{
		"body": {"Should not be saved."},
	}).AssertStatus(403)
}

func TestIncidentsCanBeMarkedAsDuplicates(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	team := tests.Team(client, owner, models.RoleOwner)
	original := tests.Incident(client, team, owner)
	duplicate := tests.Incident(client, team, owner)

	client.ActingAs(&owner).Post(client.Route("duplicates.store", "incident", duplicate.ID), url.Values{
		"duplicate_of_id": {itoa(original.ID)},
	}).AssertRedirectToRoute("incidents.show", "incident", duplicate.ID)

	updated, err := model.Find[models.Incident](client.Context(), duplicate.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.DuplicateOfID == nil || *updated.DuplicateOfID != original.ID {
		t.Errorf("expected duplicate_of_id=%d, got %v", original.ID, updated.DuplicateOfID)
	}
	if updated.Status != models.StatusResolved {
		t.Errorf("expected the duplicate to be resolved, got %s", updated.Status)
	}
}

func TestDuplicatesMustBelongToTheSameTeam(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	team := tests.Team(client, owner, models.RoleOwner)
	incident := tests.Incident(client, team, owner)

	otherOwner := client.Create(factories.User)
	otherTeam := tests.Team(client, otherOwner, models.RoleOwner)
	foreign := tests.Incident(client, otherTeam, otherOwner)

	client.ActingAs(&owner).
		From(client.Route("incidents.show", "incident", incident.ID)).
		Post(client.Route("duplicates.store", "incident", incident.ID), url.Values{
			"duplicate_of_id": {itoa(foreign.ID)},
		}).AssertRedirectBackWithErrors("duplicate_of_id")
}

func TestDuplicateLinksCanBeRemoved(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	team := tests.Team(client, owner, models.RoleOwner)
	original := tests.Incident(client, team, owner)
	duplicate := tests.Incident(client, team, owner)
	duplicate.DuplicateOfID = &original.ID
	if err := model.Save(client.Context(), &duplicate); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&owner).Delete(client.Route("duplicates.destroy", "incident", duplicate.ID)).
		AssertRedirectToRoute("incidents.show", "incident", duplicate.ID)

	updated, err := model.Find[models.Incident](client.Context(), duplicate.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.DuplicateOfID != nil {
		t.Error("expected the duplicate link to be removed")
	}
}
