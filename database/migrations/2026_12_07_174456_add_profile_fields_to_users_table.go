package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addProfileFieldsToUsersTable(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.String("username").Nullable().Unique()
		table.String("avatar_path").Nullable()
		table.Timestamp("onboarded_at").Nullable()
	})
}
