package notifications

import (
	"strings"

	"go.laravel.com/notification"
	"go.laravel.com/slack"

	"app/models"
)

// SlackTarget is the notifiable for Slack alerts: it carries the webhook the
// message is delivered to, and skips delivery when it is empty.
type SlackTarget struct {
	Webhook string
}

func (t SlackTarget) SlackRoute() slack.Route {
	return slack.Route{Webhook: t.Webhook}
}

type IncidentSlack struct {
	Incident models.Incident
	URL      string
}

func (n IncidentSlack) Messages(_ *SlackTarget) (notification.Messages, error) {
	return notification.Messages{
		Channels: []any{slack.Message{
			Text: slack.Markdownf("[%s] %s", strings.ToUpper(n.Incident.Severity), n.Incident.Title),
			Blocks: []slack.Block{
				slack.Section{
					Text: slack.Markdownf("*[%s] %s*", strings.ToUpper(n.Incident.Severity), n.Incident.Title),
					Fields: []slack.Field{
						{Label: "Status", Value: slack.Markdown(n.Incident.Status)},
						{Label: "Severity", Value: slack.Markdown(n.Incident.Severity)},
					},
				},
				slack.Actions{Elements: []slack.Element{
					slack.Button{Label: "View incident", URL: n.URL, Style: slack.Primary},
				}},
			},
		}},
	}, nil
}
