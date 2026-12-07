package features

import (
	"context"

	"go.laravel.com/feature"

	"app/models"
)

var AITriage = feature.Define("ai_triage", func(_ context.Context, _ *models.User) (bool, error) {
	return false, nil
})

var All = []feature.Definition{
	AITriage,
}
