package migrations

import (
	"context"

	"go.laravel.com/feature"
)

func createFeatureTable(ctx context.Context) error {
	return feature.CreateTable(ctx)
}
