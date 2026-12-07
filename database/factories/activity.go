package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Activity = factory.New(func(fake *factory.Faker) models.Activity {
	return models.Activity{
		Action:      "updated",
		Description: fake.Sentence(),
	}
})

var UserNotification = factory.New(func(fake *factory.Faker) models.UserNotification {
	return models.UserNotification{
		Type:    "incident",
		Message: fake.Sentence(),
	}
})
