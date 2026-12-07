package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addCategoryToIncidentsTable(ctx context.Context) error {
	return schema.Alter(ctx, "incidents", func(table *schema.Blueprint) {
		table.String("category").Default("general")
	})
}
