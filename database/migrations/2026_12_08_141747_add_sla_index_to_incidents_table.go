package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addSlaIndexToIncidentsTable(ctx context.Context) error {
	return schema.Alter(ctx, "incidents", func(table *schema.Blueprint) {
		table.Index("sla_due_at")
	})
}
