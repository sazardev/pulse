package comments

import (
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/event"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/events"
	"app/models"
)

type StoreComment struct {
	Body string `json:"body"`
}

func (f *StoreComment) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Body, rule.Required, rule.Max(2000)),
	)
}

func Store(r *web.Request) *web.Response {
	incident, err := model.FromRoute[models.Incident](r, "incident")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ViewIncident(&incident)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[StoreComment]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)

	comment := models.Comment{
		IncidentID: incident.ID,
		UserID:     user.ID,
		Body:       form.Body,
	}
	if err := model.Create(r, &comment); err != nil {
		return web.Fail(err)
	}

	if err := actions.RecordActivity(r, &incident, user.ID, "commented", "left a comment"); err != nil {
		return web.Fail(err)
	}

	url := "/incidents/" + strconv.FormatInt(incident.ID, 10)
	if err := actions.NotifyTeam(r, incident.TeamID, user.ID, "comment", user.Name+" commented on "+incident.Title, url); err != nil {
		return web.Fail(err)
	}

	mentions := actions.ExtractMentions(form.Body)
	if err := actions.NotifyMentions(r, incident.TeamID, user.ID, mentions, user.Name+" mentioned you on "+incident.Title, url); err != nil {
		return web.Fail(err)
	}

	if err := event.Dispatch(r, events.IncidentUpdated{
		IncidentID: incident.ID,
		Title:      incident.Title,
		Status:     incident.Status,
		Severity:   incident.Severity,
	}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Comment added.")

	return web.RedirectRoute("incidents.show", "incident", incident.ID)
}
