package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/broadcast"
	"go.laravel.com/broadcasttest"

	"app/database/factories"
	"app/events"
	"app/models"
	"app/tests"
)

func TestMovementsAreRecorded(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	team := tests.Team(client, owner, models.RoleOwner)
	incident := tests.Incident(client, team, owner)

	client.ActingAs(&owner).Post(client.Route("tags.store", "incident", incident.ID), url.Values{"tag": {"backend"}}).
		AssertRedirectToRoute("incidents.show", "incident", incident.ID)

	client.AssertDatabaseHas("activities", map[string]any{
		"incident_id": incident.ID,
		"team_id":     team.ID,
		"action":      "tagged",
	})
}

func TestTheActivityFeedIsTeamScoped(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	team := tests.Team(client, owner, models.RoleOwner)
	incident := tests.Incident(client, team, owner)
	client.Create(factories.Activity, func(activity *models.Activity) {
		activity.IncidentID = incident.ID
		activity.TeamID = &team.ID
		activity.UserID = owner.ID
		activity.Action = "created"
	})

	otherOwner := client.Create(factories.User)
	otherTeam := tests.Team(client, otherOwner, models.RoleOwner)
	otherIncident := tests.Incident(client, otherTeam, otherOwner)
	client.Create(factories.Activity, func(activity *models.Activity) {
		activity.IncidentID = otherIncident.ID
		activity.TeamID = &otherTeam.ID
		activity.UserID = otherOwner.ID
		activity.Action = "created"
	})

	client.ActingAs(&owner).Get("/activity").AssertOK().AssertInertia("Activity/Index").
		AssertProp("activities.0.incident_id", incident.ID)
}

func TestActivitiesAreBroadcastOnTheTeamChannel(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	team := tests.Team(client, owner, models.RoleOwner)
	incident := tests.Incident(client, team, owner)
	broadcasts := broadcasttest.New(client)

	client.ActingAs(&owner).Post(client.Route("tags.store", "incident", incident.ID), url.Values{"tag": {"backend"}}).
		AssertRedirectToRoute("incidents.show", "incident", incident.ID)

	broadcasts.AssertBroadcasted(func(e events.ActivityRecorded, b broadcasttest.Broadcast) bool {
		if e.TeamID != team.ID {
			return false
		}
		for _, channel := range b.Channels {
			if channel.Kind() == broadcast.PublicChannel {
				return false
			}
		}

		return true
	})
}
