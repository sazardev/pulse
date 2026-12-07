package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createInvitationsTable(ctx context.Context) error {
	return schema.Create(ctx, "invitations", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("team_id").Constrained().CascadeOnDelete()
		table.ForeignID("invited_by").References("users").CascadeOnDelete()
		table.String("email")
		table.String("role").Default("member")
		table.String("token").Unique()
		table.Timestamp("expires_at")
		table.Timestamps()

		table.Index("team_id", "email")
		table.Index("email")
	})
}
