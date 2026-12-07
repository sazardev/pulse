package listeners

import (
	"context"

	"go.laravel.com/queue"
	"go.laravel.com/workflow"

	"app/events"
	"app/jobs"
	"app/workflows"
)

func NotifyOnCall(ctx context.Context, e events.IncidentOpened) error {
	_, err := queue.Dispatch(ctx, jobs.NotifyOnCall{IncidentID: e.IncidentID})

	return err
}

func NotifyWebhook(ctx context.Context, e events.IncidentOpened) error {
	_, err := queue.Dispatch(ctx, jobs.NotifyWebhook{IncidentID: e.IncidentID})

	return err
}

func NotifySlack(ctx context.Context, e events.IncidentOpened) error {
	_, err := queue.Dispatch(ctx, jobs.NotifySlack{IncidentID: e.IncidentID})

	return err
}

func StartEscalation(ctx context.Context, e events.IncidentOpened) error {
	_, err := workflow.Start(ctx, workflows.Escalation{IncidentID: e.IncidentID})

	return err
}
