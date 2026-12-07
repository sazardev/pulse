package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createMessageReactionsTable(ctx context.Context) error {
	return schema.Create(ctx, "message_reactions", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("message_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("emoji")
		table.Timestamps()

		table.Unique("message_id", "user_id", "emoji")
	})
}
