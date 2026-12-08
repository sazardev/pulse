package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func addTeamToActivitiesTable(ctx context.Context) error {
	err := schema.Alter(ctx, "activities", func(table *schema.Blueprint) {
		table.ForeignID("team_id").Nullable().References("teams").CascadeOnDelete()
		table.Index("team_id", "created_at")
	})
	if err != nil {
		return err
	}

	_, err = db.Exec(ctx, `update activities
		set team_id = incidents.team_id
		from incidents
		where activities.incident_id = incidents.id and activities.team_id is null`)

	return err
}
