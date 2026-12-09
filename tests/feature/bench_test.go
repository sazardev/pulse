package feature_test

import (
	"testing"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func BenchmarkDashboard(b *testing.B) {
	client := tests.New(b)
	user := client.Create(factories.User)
	team := tests.Team(client, user, models.RoleOwner)
	for range 20 {
		tests.Incident(client, team, user)
	}

	b.ResetTimer()
	for range b.N {
		client.ActingAs(&user).Get("/app").AssertOK()
	}
}
