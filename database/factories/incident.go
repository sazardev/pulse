package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Incident = factory.New(func(fake *factory.Faker) models.Incident {
	return models.Incident{
		Title:       fake.Sentence(),
		Description: fake.Paragraph(),
		Severity:    fake.Pick(models.Severities...),
		Status:      models.StatusOpen,
	}
})

func Critical(_ *factory.Faker, incident *models.Incident) {
	incident.Severity = models.SeverityCritical
}

func Resolved(fake *factory.Faker, incident *models.Incident) {
	incident.Status = models.StatusResolved
	incident.ResolvedAt = new(fake.Now())
}

var Comment = factory.New(func(fake *factory.Faker) models.Comment {
	return models.Comment{
		Body: fake.Sentence(),
	}
})
