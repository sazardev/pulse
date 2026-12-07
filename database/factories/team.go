package factories

import (
	"time"

	"go.laravel.com/factory"

	"app/models"
)

var Team = factory.New(func(fake *factory.Faker) models.Team {
	return models.Team{
		Name: fake.Company(),
		Slug: fake.Unique().Slug(),
	}
})

var TeamMember = factory.New(func(fake *factory.Faker) models.TeamMember {
	return models.TeamMember{
		Role: models.RoleMember,
	}
})

var Invitation = factory.New(func(fake *factory.Faker) models.Invitation {
	return models.Invitation{
		Email:     fake.Unique().Email(),
		Role:      models.RoleMember,
		Token:     fake.UUID(),
		ExpiresAt: fake.Future(7 * 24 * time.Hour),
	}
})
