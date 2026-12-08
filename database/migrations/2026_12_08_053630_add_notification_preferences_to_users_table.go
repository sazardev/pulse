package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addNotificationPreferencesToUsersTable(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.Boolean("notify_mentions").Default(true)
		table.Boolean("notify_assigned").Default(true)
		table.Boolean("notify_comments").Default(true)
	})
}
