package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createActivitiesTable(ctx context.Context) error {
	return schema.Create(ctx, "activities", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("incident_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("action")
		table.Text("description")
		table.Timestamps()

		table.Index("incident_id", "created_at")
	})
}
