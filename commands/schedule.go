package commands

import (
	"context"

	"go.laravel.com/schedule"

	"app/tasks"
)

func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Call("check-slas", tasks.CheckSLAs).EveryFiveMinutes()
	s.Call("prune-notifications", tasks.PruneNotifications).Daily()
}
