package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addPostmortemAndDuplicateToIncidentsTable(ctx context.Context) error {
	return schema.Alter(ctx, "incidents", func(table *schema.Blueprint) {
		table.Text("postmortem").Nullable()
		table.BigInteger("duplicate_of_id").Nullable()
		table.Index("duplicate_of_id")
	})
}
