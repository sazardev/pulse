package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createIncidentWatchersTable(ctx context.Context) error {
	return schema.Create(ctx, "incident_watchers", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("incident_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.Timestamps()

		table.Unique("incident_id", "user_id")
		table.Index("user_id")
	})
}
