package postmortems

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type UpdatePostmortem struct {
	Body string `json:"body"`
}

func (f *UpdatePostmortem) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Body, rule.Required, rule.Max(20000)),
	)
}

// Update saves the incident's postmortem notes.
func Update(r *web.Request) *web.Response {
	incident, err := model.FromRoute[models.Incident](r, "incident")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.UpdateIncident(&incident)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UpdatePostmortem]()
	if err != nil {
		return web.Fail(err)
	}

	incident.Postmortem = &form.Body
	if err := model.Save(r, &incident); err != nil {
		return web.Fail(err)
	}

	if err := actions.RecordActivity(r, &incident, models.CurrentUser(r).ID, "postmortem", "updated the postmortem"); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Postmortem saved.")

	return web.RedirectRoute("incidents.show", "incident", incident.ID)
}
