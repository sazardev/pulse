package incidentassignments

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/mails"
	"app/models"
)

type StoreAssignment struct {
	AssigneeID int64 `json:"assignee_id"`
}

func (f *StoreAssignment) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.AssigneeID, rule.Required),
	)
}

func Store(r *web.Request) *web.Response {
	incident, err := model.FromRoute[models.Incident](r, "incident")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.UpdateIncident(&incident)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[StoreAssignment]()
	if err != nil {
		return web.Fail(err)
	}

	assignee, err := model.Query[models.User]().Where("id", "=", form.AssigneeID).First(r)
	if err != nil {
		return web.Invalid("assignee_id", "The selected user doesn't exist.")
	}

	isMember, err := models.IsTeamMember(r, incident.TeamID, assignee.ID)
	if err != nil {
		return web.Fail(err)
	}
	if !isMember {
		return web.Invalid("assignee_id", "The selected user isn't a member of this team.")
	}

	incident.AssigneeID = &assignee.ID
	if err := model.Save(r, &incident); err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	if err := actions.RecordActivity(r, &incident, user.ID, "assigned", "assigned the incident to "+assignee.Name); err != nil {
		return web.Fail(err)
	}

	url := "/incidents/" + itoa(incident.ID)
	if assignee.ID != user.ID {
		if err := actions.NotifyTeam(r, incident.TeamID, user.ID, "assignment", user.Name+" assigned you an incident: "+incident.Title, url); err != nil {
			return web.Fail(err)
		}
	}

	if assignee.ID != user.ID && assignee.NotifyAssigned {
		if err := mail.To(assignee.MailAddress()).Queue(r, mails.IncidentAssigned{Incident: incident, URL: url, Assignee: assignee.Name}); err != nil {
			return web.Fail(err)
		}
	}

	inertia.Flash(r, "status", "Incident assigned.")

	return web.RedirectRoute("incidents.show", "incident", incident.ID)
}

func Destroy(r *web.Request) *web.Response {
	incident, err := model.FromRoute[models.Incident](r, "incident")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.UpdateIncident(&incident)); err != nil {
		return web.Fail(err)
	}

	incident.AssigneeID = nil
	if err := model.Save(r, &incident); err != nil {
		return web.Fail(err)
	}

	if err := actions.RecordActivity(r, &incident, models.CurrentUser(r).ID, "assigned", "unassigned the incident"); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Incident unassigned.")

	return web.RedirectRoute("incidents.show", "incident", incident.ID)
}

func itoa(id int64) string {
	const digits = "0123456789"
	if id == 0 {
		return "0"
	}

	buf := [20]byte{}
	i := len(buf)
	for id > 0 {
		i--
		buf[i] = digits[id%10]
		id /= 10
	}

	return string(buf[i:])
}
