package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var IncidentWatcher = factory.New(func(fake *factory.Faker) models.IncidentWatcher {
	return models.IncidentWatcher{}
})

var IncidentTag = factory.New(func(fake *factory.Faker) models.IncidentTag {
	return models.IncidentTag{Tag: "backend"}
})

var Attachment = factory.New(func(fake *factory.Faker) models.Attachment {
	return models.Attachment{
		Name: "app.log",
		Path: "attachments/app.log",
		Mime: "text/plain",
		Size: 1024,
	}
})
