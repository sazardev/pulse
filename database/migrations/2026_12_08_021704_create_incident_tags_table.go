package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createIncidentTagsTable(ctx context.Context) error {
	return schema.Create(ctx, "incident_tags", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("incident_id").Constrained().CascadeOnDelete()
		table.String("tag")
		table.Timestamps()

		table.Unique("incident_id", "tag")
		table.Index("tag")
	})
}
