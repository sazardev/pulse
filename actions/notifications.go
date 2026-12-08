package actions

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/event"
	"go.laravel.com/model"

	"app/events"
	"app/models"
)

func RecordActivity(ctx context.Context, incident *models.Incident, userID int64, action, description string) error {
	activity := models.Activity{
		IncidentID:  incident.ID,
		TeamID:      &incident.TeamID,
		UserID:      userID,
		Action:      action,
		Description: description,
	}
	if err := model.Create(ctx, &activity); err != nil {
		return err
	}

	actorName := ""
	if user := auth.User[models.User](ctx); user != nil {
		actorName = user.Name
	}

	return event.Dispatch(ctx, events.ActivityRecorded{
		ActivityID:     activity.ID,
		TeamID:         incident.TeamID,
		IncidentID:     incident.ID,
		IncidentNumber: incident.Number(),
		UserName:       actorName,
		Action:         action,
		Description:    description,
	})
}

// NotifyTeam creates an in-app notification for every team member except the actor.
func NotifyTeam(ctx context.Context, teamID, exceptUserID int64, nType, message, url string) error {
	members, err := model.Query[models.TeamMember]().
		Where("team_id", "=", teamID).
		Get(ctx)
	if err != nil {
		return err
	}

	for _, member := range members {
		if member.UserID == exceptUserID {
			continue
		}

		notification := models.UserNotification{
			UserID:  member.UserID,
			Type:    nType,
			Message: message,
			URL:     &url,
		}
		if err := model.Create(ctx, &notification); err != nil {
			return err
		}

		if err := event.Dispatch(ctx, events.NotificationCreated{
			UserID:  member.UserID,
			Message: message,
			URL:     url,
		}); err != nil {
			return err
		}
	}

	return nil
}

func MarkNotificationsRead(ctx context.Context, userID int64) error {
	now := date.Now(ctx)

	_, err := model.Query[models.UserNotification]().
		Where("user_id", "=", userID).
		WhereNull("read_at").
		Update(ctx, map[string]any{"read_at": now})

	return err
}
