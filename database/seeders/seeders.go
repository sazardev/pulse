package seeders

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
)

var All = []laravel.Seeder{
	{Name: "database", Run: database},
}

func database(ctx context.Context) error {
	owner, err := factories.User.Create(ctx, func(user *models.User) {
		user.Name = "Test User"
		user.Email = "test@example.com"
		user.Username = new("test")
	})
	if err != nil {
		return err
	}

	admin, err := factories.User.Create(ctx, func(user *models.User) {
		user.Name = "Ana Admin"
		user.Email = "ana@example.com"
		user.Username = new("ana")
	})
	if err != nil {
		return err
	}

	member, err := factories.User.Create(ctx, func(user *models.User) {
		user.Name = "Luis Member"
		user.Email = "luis@example.com"
		user.Username = new("luis")
	})
	if err != nil {
		return err
	}

	team := models.Team{OwnerID: owner.ID, Name: "Acme Inc", Slug: "acme"}
	if err := model.Create(ctx, &team); err != nil {
		return err
	}

	for _, membership := range []models.TeamMember{
		{TeamID: team.ID, UserID: owner.ID, Role: models.RoleOwner},
		{TeamID: team.ID, UserID: admin.ID, Role: models.RoleAdmin},
		{TeamID: team.ID, UserID: member.ID, Role: models.RoleMember},
	} {
		if err := model.Create(ctx, &membership); err != nil {
			return err
		}
	}

	incidents := []models.Incident{
		{Title: "Checkout API returning 500s", Description: "Payment endpoint fails for ~30% of requests since the last deploy.", Category: "outage", Severity: models.SeverityCritical, Status: models.StatusOpen},
		{Title: "Search results are stale", Description: "The search index lags behind by several hours.", Category: "performance", Severity: models.SeverityMedium, Status: models.StatusAcknowledged},
		{Title: "Login page slow in Europe", Description: "TTFB above 3s from eu-west.", Category: "performance", Severity: models.SeverityHigh, Status: models.StatusInvestigating},
	}

	for i := range incidents {
		incidents[i].TeamID = team.ID
		incidents[i].UserID = owner.ID
		if err := model.Create(ctx, &incidents[i]); err != nil {
			return err
		}
	}

	return nil
}
