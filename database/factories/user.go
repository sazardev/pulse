package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var User = factory.New(func(fake *factory.Faker) models.User {
	return models.User{
		Name:            fake.Name(),
		Email:           fake.Unique().Email(),
		EmailVerifiedAt: new(fake.Now()),
		OnboardedAt:     new(fake.Now()),
		NotifyMentions:  true,
		NotifyAssigned:  true,
		NotifyComments:  true,
		Password:        fake.Password(),
	}
})

func Unverified(_ *factory.Faker, user *models.User) {
	user.EmailVerifiedAt = nil
}

func NotOnboarded(_ *factory.Faker, user *models.User) {
	user.OnboardedAt = nil
}
