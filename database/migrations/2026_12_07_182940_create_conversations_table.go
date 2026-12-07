package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createConversationsTable(ctx context.Context) error {
	return schema.Create(ctx, "conversations", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("team_id").Constrained().CascadeOnDelete()
		table.ForeignID("created_by").References("users").CascadeOnDelete()
		table.String("name").Nullable()
		table.String("type").Default("general")
		table.Timestamps()

		table.Index("team_id", "type")
	})
}
