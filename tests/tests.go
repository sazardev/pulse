package tests

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/bootstrap"
	"app/database/factories"
	"app/models"
)

func New(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	with = append([]laraveltest.Option{
		laraveltest.Env(map[string]string{
			"APP_ENV":              "testing",
			"APP_DEBUG":            "true",
			"BCRYPT_ROUNDS":        "4",
			"BROADCAST_CONNECTION": "discard",
			"CACHE_STORE":          "memory",
			"FEATURE_STORE":        "memory",
			"INERTIA_SSR":          "false",
			"MAIL_MAILER":          "log",
			"OTEL_SDK_DISABLED":    "true",
			"QUEUE_CONNECTION":     "sync",
			"SEARCH_ENGINE":        "database",
			"SESSION_DRIVER":       "memory",
			"SMS_SENDER":           "log",
			"WORKFLOW_STORE":       "memory",
		}),
		laraveltest.RefreshDatabase,
	}, with...)

	return laraveltest.New(t, bootstrap.Options(), with...)
}

// Team creates a team owned by the user, with the user as a member of the given role.
func Team(client *laraveltest.Client, user models.User, role string) models.Team {
	team := client.Create(factories.Team, func(team *models.Team) {
		team.OwnerID = user.ID
	})

	client.Create(factories.TeamMember, func(member *models.TeamMember) {
		member.TeamID = team.ID
		member.UserID = user.ID
		member.Role = role
	})

	return team
}

// Join adds the user to the team with the given role.
func Join(client *laraveltest.Client, team models.Team, user models.User, role string) models.TeamMember {
	return client.Create(factories.TeamMember, func(member *models.TeamMember) {
		member.TeamID = team.ID
		member.UserID = user.ID
		member.Role = role
	})
}

func Incident(client *laraveltest.Client, team models.Team, reporter models.User) models.Incident {
	return client.Create(factories.Incident, func(incident *models.Incident) {
		incident.TeamID = team.ID
		incident.UserID = reporter.ID
	})
}

func APIToken(t *testing.T, client *laraveltest.Client, user models.User, raw string) models.APIToken {
	t.Helper()

	sum := sha256.Sum256([]byte(raw))
	token := models.APIToken{
		UserID: user.ID,
		Name:   "Test token",
		Token:  hex.EncodeToString(sum[:]),
	}
	if err := model.Create(client.Context(), &token); err != nil {
		t.Fatal(err)
	}

	return token
}
