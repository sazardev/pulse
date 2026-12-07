package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createIncidentsTable(ctx context.Context) error {
	return schema.Create(ctx, "incidents", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("team_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("assignee_id").Nullable().References("users")
		table.String("title")
		table.Text("description")
		table.String("severity").Default("medium")
		table.String("status").Default("open")
		table.Timestamp("acknowledged_at").Nullable()
		table.Timestamp("resolved_at").Nullable()
		table.Timestamp("closed_at").Nullable()
		table.Timestamp("sla_due_at").Nullable()
		table.Timestamps()

		table.Index("team_id", "status")
		table.Index("status", "severity")
		table.Index("created_at")
	})
}
