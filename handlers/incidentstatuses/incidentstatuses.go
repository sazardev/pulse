package incidentstatuses

import (
	"errors"
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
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

	if err := actions.ChangeStatus(r, &incident, form.Status); err != nil {
		if errors.Is(err, actions.ErrInvalidTransition) {
			return web.Invalid("status", "The incident can't move to that status.")
		}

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

	inertia.Flash(r, "status", "Status updated.")

	return web.RedirectRoute("incidents.show", "incident", incident.ID)
}
