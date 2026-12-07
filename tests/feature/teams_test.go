package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestUsersCanCreateATeam(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Post("/teams", url.Values{"name": {"Rocket Lab"}}).AssertRedirect("/team")

	client.AssertDatabaseHas("teams", map[string]any{"name": "Rocket Lab"})
	client.AssertDatabaseHas("team_members", map[string]any{"user_id": user.ID, "role": models.RoleOwner})
}

func TestTeamNameIsRequired(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).From("/teams/create").Post("/teams", url.Values{}).
		AssertRedirectBackWithErrors("name")

	client.AssertDatabaseCount("teams", 0)
}

func TestTeamSlugsAreUnique(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Post("/teams", url.Values{"name": {"Acme"}}).AssertRedirect("/team")
	client.ActingAs(&user).Post("/teams", url.Values{"name": {"Acme"}}).AssertRedirect("/team")

	first, err := model.Query[models.Team]().Where("slug", "=", "acme").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	second, err := model.Query[models.Team]().Where("slug", "=", "acme-2").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if first.ID == second.ID {
		t.Error("expected two different teams")
	}
}

func TestUsersCanSwitchBetweenTheirTeams(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	tests.Team(client, user, models.RoleOwner)
	second := tests.Team(client, user, models.RoleOwner)

	client.ActingAs(&user).Post(client.Route("teamswitches.store", "team", second.ID), url.Values{}).
		AssertRedirect("/app")

	client.ActingAs(&user).Get("/team").AssertOK().AssertInertia("Teams/Show").AssertProp("team.id", second.ID)
}

func TestAdminsCanRenameTheirTeam(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User)
	tests.Team(client, admin, models.RoleAdmin)

	client.ActingAs(&admin).Put("/team", url.Values{"name": {"Renamed"}}).AssertRedirect("/team")

	client.AssertDatabaseHas("teams", map[string]any{"name": "Renamed"})
}

func TestMembersCannotRenameTheirTeam(t *testing.T) {
	client := tests.New(t)
	member := client.Create(factories.User)
	tests.Team(client, member, models.RoleMember)

	client.ActingAs(&member).Put("/team", url.Values{"name": {"Hacked"}}).AssertStatus(403)
}

func TestOnlyOwnersCanDeleteATeam(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User)
	team := tests.Team(client, admin, models.RoleAdmin)

	client.ActingAs(&admin).Delete("/team").AssertStatus(403)

	owner := client.Create(factories.User)
	tests.Join(client, team, owner, models.RoleOwner)

	client.ActingAs(&owner).Delete("/team").AssertRedirect("/teams")
	client.AssertDatabaseMissing("teams", map[string]any{"id": team.ID})
}
