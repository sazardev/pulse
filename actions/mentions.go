package actions

import (
	"context"

	"go.laravel.com/auth"
	"regexp"
	"strings"

	"go.laravel.com/event"
	"go.laravel.com/mail"
	"go.laravel.com/model"

	"app/events"
	"app/mails"
	"app/models"
)

var mentionPattern = regexp.MustCompile(`@([a-zA-Z0-9_.-]+)`)

// ExtractMentions returns the lowercased handles mentioned with @ in the body.
func ExtractMentions(body string) map[string]bool {
	mentions := map[string]bool{}
	for _, match := range mentionPattern.FindAllStringSubmatch(body, -1) {
		mentions[strings.ToLower(match[1])] = true
	}

	return mentions
}

// NotifyMentions notifies the team members whose handle appears in mentions.
func NotifyMentions(ctx context.Context, teamID, exceptUserID int64, mentions map[string]bool, message, url string) error {
	if len(mentions) == 0 {
		return nil
	}

	members, err := model.Query[models.TeamMember]().
		Where("team_id", "=", teamID).
		With("user").
		Get(ctx)
	if err != nil {
		return err
	}

	for _, member := range members {
		if member.User == nil || member.UserID == exceptUserID {
			continue
		}
		if !mentions[strings.ToLower(member.User.Handle())] {
			continue
		}

		notification := models.UserNotification{
			UserID:  member.UserID,
			Type:    "mention",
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

		if member.User.NotifyMentions {
			actor := "A teammate"
			if user := auth.User[models.User](ctx); user != nil {
				actor = user.Name
			}
			if err := mail.To(member.User.MailAddress()).Queue(ctx, mails.Mentioned{Message: message, URL: url, Actor: actor}); err != nil {
				return err
			}
		}
	}

	return nil
}
