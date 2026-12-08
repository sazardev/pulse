package duplicates

import (
	"fmt"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type StoreDuplicate struct {
	DuplicateOfID int64 `json:"duplicate_of_id"`
}

func (f *StoreDuplicate) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.DuplicateOfID, rule.Required),
	)
}

// Store links the incident to another one as its duplicate and resolves it.
func Store(r *web.Request) *web.Response {
	incident, err := model.FromRoute[models.Incident](r, "incident")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.UpdateIncident(&incident)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[StoreDuplicate]()
	if err != nil {
		return web.Fail(err)
	}

	if form.DuplicateOfID == incident.ID {
		return web.Invalid("duplicate_of_id", "An incident can't be a duplicate of itself.")
	}

	target, err := model.Query[models.Incident]().
		Where("id", "=", form.DuplicateOfID).
		Where("team_id", "=", incident.TeamID).
		First(r)
	if err != nil {
		return web.Invalid("duplicate_of_id", "The original incident doesn't exist in this team.")
	}

	if target.DuplicateOfID != nil && *target.DuplicateOfID == incident.ID {
		return web.Invalid("duplicate_of_id", "Those two incidents can't be duplicates of each other.")
	}

	incident.DuplicateOfID = &target.ID
	if err := model.Save(r, &incident); err != nil {
		return web.Fail(err)
	}

	if !incident.IsResolved() {
		if err := actions.ChangeStatus(r, &incident, models.StatusResolved); err != nil {
			return web.Fail(err)
		}
	}

	if err := actions.RecordActivity(r, &incident, models.CurrentUser(r).ID, "duplicate", fmt.Sprintf("marked this incident as a duplicate of %s", target.Number())); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Incident marked as duplicate.")

	return web.RedirectRoute("incidents.show", "incident", incident.ID)
}

// Destroy removes the duplicate link.
func Destroy(r *web.Request) *web.Response {
	incident, err := model.FromRoute[models.Incident](r, "incident")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.UpdateIncident(&incident)); err != nil {
		return web.Fail(err)
	}

	incident.DuplicateOfID = nil
	if err := model.Save(r, &incident); err != nil {
		return web.Fail(err)
	}

	if err := actions.RecordActivity(r, &incident, models.CurrentUser(r).ID, "duplicate", "removed the duplicate link"); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Duplicate link removed.")

	return web.RedirectRoute("incidents.show", "incident", incident.ID)
}
