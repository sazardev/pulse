package feature_test

import (
	"net/http"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/httpclienttest"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/mails"
	"app/models"
	"app/services"
	"app/tasks"
	"app/tests"
)

func TestIncidentsCanBeSearched(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	team := tests.Team(client, user, models.RoleOwner)
	tests.Incident(client, team, user)
	client.Create(factories.Incident, func(incident *models.Incident) {
		incident.TeamID = team.ID
		incident.UserID = user.ID
		incident.Title = "Database outage in production"
		incident.Description = "The primary is unreachable."
	})

	client.ActingAs(&user).Get("/app?search=database").AssertOK().
		AssertInertia("Incidents/Index").
		AssertProp("incidents.total", 1)
}

func TestTheIncidentListIsPaginated(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	team := tests.Team(client, user, models.RoleOwner)

	for range 11 {
		tests.Incident(client, team, user)
	}

	client.ActingAs(&user).Get("/app").AssertOK().
		AssertInertia("Incidents/Index").
		AssertProp("incidents.per_page", 9).
		AssertProp("incidents.total", 11).
		AssertProp("incidents.last_page", 2)
}

func TestCriticalIncidentsTriggerTheWebhook(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	tests.Team(client, user, models.RoleOwner)
	httpFake := httpclienttest.New(client)
	services.From(client.Context()).AlertWebhookURL = "https://alerts.test/webhook"

	client.ActingAs(&user).Post("/incidents", url.Values{
		"title":       {"Payments down"},
		"description": {"Everything fails."},
		"category":    {"outage"},
		"severity":    {models.SeverityCritical},
	}).AssertRedirectContains("/incidents/")

	httpFake.AssertSent(func(req *httpclienttest.Request) bool {
		return req.Method == http.MethodPost && req.URL == "https://alerts.test/webhook"
	})
}

func TestNoWebhookIsSentWithoutAURL(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	tests.Team(client, user, models.RoleOwner)
	httpFake := httpclienttest.New(client)

	client.ActingAs(&user).Post("/incidents", url.Values{
		"title":       {"Minor bug"},
		"description": {"Just a typo."},
		"category":    {"general"},
		"severity":    {models.SeverityLow},
	}).AssertRedirectContains("/incidents/")

	httpFake.AssertNothingSent()
}

func TestTheSLASweepEscalatesOverdueIncidents(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	team := tests.Team(client, user, models.RoleOwner)
	incident := tests.Incident(client, team, user)
	incident.Severity = models.SeverityMedium
	incident.Status = models.StatusOpen
	past := time.Now().Add(-time.Hour)
	incident.SLADueAt = &past
	if err := model.Save(client.Context(), &incident); err != nil {
		t.Fatal(err)
	}

	if err := tasks.CheckSLAs(client.Context()); err != nil {
		t.Fatal(err)
	}

	updated, err := model.Find[models.Incident](client.Context(), incident.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.EscalatedAt == nil {
		t.Error("expected the incident to be marked as escalated")
	}
	if updated.Severity != models.SeverityHigh {
		t.Errorf("expected severity to be escalated to high, got %s", updated.Severity)
	}
}

func TestResolvedIncidentsAreNotSLASwept(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	team := tests.Team(client, user, models.RoleOwner)
	incident := tests.Incident(client, team, user)
	incident.Status = models.StatusResolved
	past := time.Now().Add(-time.Hour)
	incident.SLADueAt = &past
	if err := model.Save(client.Context(), &incident); err != nil {
		t.Fatal(err)
	}

	if err := tasks.CheckSLAs(client.Context()); err != nil {
		t.Fatal(err)
	}

	updated, err := model.Find[models.Incident](client.Context(), incident.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.EscalatedAt != nil {
		t.Error("expected a resolved incident to be left alone")
	}
}

func TestOldReadNotificationsArePruned(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	read := client.Create(factories.UserNotification, func(n *models.UserNotification) {
		n.UserID = user.ID
		timestamp := time.Now()
		n.ReadAt = &timestamp
	})
	unread := client.Create(factories.UserNotification, func(n *models.UserNotification) {
		n.UserID = user.ID
	})

	client.Travel(31 * 24 * time.Hour)

	if err := tasks.PruneNotifications(client.Context()); err != nil {
		t.Fatal(err)
	}

	client.AssertDatabaseMissing("user_notifications", map[string]any{"id": read.ID})
	client.AssertDatabaseHas("user_notifications", map[string]any{"id": unread.ID})
}

func TestTheTeamOwnerIsEmailedWhenAnIncidentIsReported(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	tests.Team(client, user, models.RoleOwner)
	emails := mailtest.New(client)

	client.ActingAs(&user).Post("/incidents", url.Values{
		"title":       {"Mail test"},
		"description": {"Should send an email."},
		"category":    {"general"},
		"severity":    {models.SeverityHigh},
	}).AssertRedirectContains("/incidents/")

	emails.AssertSent(func(m mails.IncidentOpened, email *mail.Email) bool {
		return m.URL != "" && len(email.To) > 0
	})
}
