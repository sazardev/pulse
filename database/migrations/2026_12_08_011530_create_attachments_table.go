package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAttachmentsTable(ctx context.Context) error {
	return schema.Create(ctx, "attachments", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("incident_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.String("path")
		table.String("mime")
		table.BigInteger("size")
		table.Timestamps()

		table.Index("incident_id")
	})
}
