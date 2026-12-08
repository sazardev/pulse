package apiincidents

import (
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/event"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/events"
	"app/models"
)

type Filters struct {
	Status   string `json:"status"`
	Severity string `json:"severity"`
}

type StoreIncident struct {
	TeamID      int64  `json:"team_id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Category    string `json:"category"`
	Severity    string `json:"severity"`
}

func (f *StoreIncident) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(255)),
		rule.Field(&f.Description, rule.Required, rule.Max(5000)),
		rule.Field(&f.Category, rule.Required, rule.In(models.Categories...)),
		rule.Field(&f.Severity, rule.Required, rule.In(models.Severities...)),
	)
}

type StatusUpdate struct {
	Status string `json:"status"`
}

func (f *StatusUpdate) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Status, rule.Required, rule.In(models.Statuses...)),
	)
}

func Index(r *web.Request) *web.Response {
	user := r.User[models.User]()

	teamIDs, err := models.TeamIDsFor(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}

	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}

	query := model.Query[models.Incident]().WhereIn("team_id", teamIDs).Latest("created_at")
	if filters.Status != "" {
		query = query.Where("status", "=", filters.Status)
	}
	if filters.Severity != "" {
		query = query.Where("severity", "=", filters.Severity)
	}

	page, err := query.Paginate(r, r.Page(15))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(page)
}

func Store(r *web.Request) *web.Response {
	user := r.User[models.User]()

	form, err := r.Validate[StoreIncident]()
	if err != nil {
		return web.Fail(err)
	}

	teamID := form.TeamID
	if teamID == 0 {
		ids, err := models.TeamIDsFor(r, user.ID)
		if err != nil {
			return web.Fail(err)
		}
		if len(ids) == 0 {
			return web.Invalid("team_id", "You don't belong to any team yet.")
		}
		teamID = ids[0]
	}

	isMember, err := models.IsTeamMember(r, teamID, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	if !isMember {
		return web.Invalid("team_id", "You aren't a member of that team.")
	}

	due := date.Now(r).Add(models.SLAWindow(form.Severity))
	incident := models.Incident{
		TeamID:      teamID,
		UserID:      user.ID,
		Title:       form.Title,
		Description: form.Description,
		Category:    form.Category,
		Severity:    form.Severity,
		Status:      models.StatusOpen,
		SLADueAt:    &due,
	}
	if err := model.Create(r, &incident); err != nil {
		return web.Fail(err)
	}

	if err := actions.RecordActivity(r, &incident, user.ID, "created", "reported the incident via the API"); err != nil {
		return web.Fail(err)
	}

	if err := event.Dispatch(r, events.IncidentOpened{IncidentID: incident.ID, Title: incident.Title, Severity: incident.Severity}); err != nil {
		return web.Fail(err)
	}

	return web.Created(incident)
}

func Show(r *web.Request) *web.Response {
	incident, err := model.FromRoute[models.Incident](r, "incident")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ViewIncident(&incident)); err != nil {
		return web.Fail(err)
	}

	incident, err = model.Query[models.Incident]().With("user").With("assignee").Find(r, incident.ID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(incident)
}

func UpdateStatus(r *web.Request) *web.Response {
	incident, err := model.FromRoute[models.Incident](r, "incident")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ViewIncident(&incident)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[StatusUpdate]()
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.ChangeStatus(r, &incident, form.Status); err != nil {
		if errors.Is(err, actions.ErrInvalidTransition) {
			return web.Invalid("status", "The incident can't move to that status.")
		}

		return web.Fail(err)
	}

	return web.JSON(incident)
}
