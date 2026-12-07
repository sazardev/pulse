package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createMessagesTable(ctx context.Context) error {
	return schema.Create(ctx, "messages", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("conversation_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("parent_id").Nullable().References("messages").CascadeOnDelete()
		table.String("kind").Default("message")
		table.Text("body")
		table.Timestamps()

		table.Index("conversation_id", "created_at")
	})
}
