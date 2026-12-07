package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addSearchAndEscalationToIncidentsTable(ctx context.Context) error {
	return schema.Alter(ctx, "incidents", func(table *schema.Blueprint) {
		table.Timestamp("escalated_at").Nullable()
		table.FullText("description")
	})
}
