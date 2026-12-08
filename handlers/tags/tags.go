package tags

import (
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type StoreTag struct {
	Tag string `json:"tag"`
}

func (f *StoreTag) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Tag, rule.Required, rule.Max(30), rule.Regex(`^[a-zA-Z0-9-]+$`)),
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

	form, err := r.Validate[StoreTag]()
	if err != nil {
		return web.Fail(err)
	}

	tag := strings.ToLower(form.Tag)

	exists, err := model.Query[models.IncidentTag]().
		Where("incident_id", "=", incident.ID).
		Where("tag", "=", tag).
		Exists(r)
	if err != nil {
		return web.Fail(err)
	}

	if !exists {
		tag := models.IncidentTag{IncidentID: incident.ID, Tag: tag}
		if err := model.Create(r, &tag); err != nil && !db.IsUniqueViolation(err) {
			return web.Fail(err)
		}

		if err := actions.RecordActivity(r, &incident, models.CurrentUser(r).ID, "tagged", "added the tag #"+tag.Tag); err != nil {
			return web.Fail(err)
		}
	}

	return web.RedirectRoute("incidents.show", "incident", incident.ID)
}

func Destroy(r *web.Request) *web.Response {
	tag, err := model.FromRoute[models.IncidentTag](r, "tag")
	if err != nil {
		return web.Fail(err)
	}

	incident, err := model.Find[models.Incident](r, tag.IncidentID)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ViewIncident(&incident)); err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &tag); err != nil {
		return web.Fail(err)
	}

	if err := actions.RecordActivity(r, &incident, models.CurrentUser(r).ID, "untagged", "removed the tag #"+tag.Tag); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("incidents.show", "incident", incident.ID)
}
