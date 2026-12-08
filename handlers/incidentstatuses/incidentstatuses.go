package incidentstatuses

import (
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/date"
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

type StoreStatus struct {
	Status string `json:"status"`
}

func (f *StoreStatus) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Status, rule.Required, rule.In(models.Statuses...)),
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

	form, err := r.Validate[StoreStatus]()
	if err != nil {
		return web.Fail(err)
	}

	if !models.CanTransition(incident.Status, form.Status) {
		return web.Invalid("status", "The incident can't move to that status.")
	}

	now := date.Now(r)
	switch form.Status {
	case models.StatusAcknowledged:
		incident.AcknowledgedAt = &now
	case models.StatusResolved:
		incident.ResolvedAt = &now
	case models.StatusClosed:
		incident.ClosedAt = &now
	case models.StatusOpen:
		incident.ResolvedAt = nil
		incident.ClosedAt = nil
	}
	incident.Status = form.Status

	if err := model.Save(r, &incident); err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	if err := actions.RecordActivity(r, &incident, user.ID, "status", "changed the status to "+form.Status); err != nil {
		return web.Fail(err)
	}

	url := "/incidents/" + strconv.FormatInt(incident.ID, 10)
	if err := actions.NotifyTeam(r, incident.TeamID, user.ID, "status", user.Name+" marked "+incident.Number()+" as "+form.Status, url); err != nil {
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

	inertia.Flash(r, "status", "Status updated.")

	return web.RedirectRoute("incidents.show", "incident", incident.ID)
}
