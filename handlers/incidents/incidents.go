package incidents

import (
	"fmt"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/event"
	"go.laravel.com/feature"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/events"
	"app/features"
	"app/models"
	teamctx "app/support/teams"
)

var slaWindows = map[string]time.Duration{
	models.SeverityCritical: 4 * time.Hour,
	models.SeverityHigh:     8 * time.Hour,
	models.SeverityMedium:   24 * time.Hour,
	models.SeverityLow:      72 * time.Hour,
}

type Filters struct {
	Status   string `json:"status"`
	Severity string `json:"severity"`
	Search   string `json:"search"`
}

type StoreIncident struct {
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

type UpdateIncident struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Category    string `json:"category"`
	Severity    string `json:"severity"`
}

func (f *UpdateIncident) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(255)),
		rule.Field(&f.Description, rule.Required, rule.Max(5000)),
		rule.Field(&f.Category, rule.Required, rule.In(models.Categories...)),
		rule.Field(&f.Severity, rule.Required, rule.In(models.Severities...)),
	)
}

func Index(r *web.Request) *web.Response {
	team := teamctx.FromContext(r)

	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}

	incidents, err := filter(team.ID, filters).With("user").With("assignee").Latest("created_at").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	stats := map[string]int{}
	for _, status := range models.Statuses {
		count, err := model.Query[models.Incident]().
			Where("team_id", "=", team.ID).
			Where("status", "=", status).
			Count(r)
		if err != nil {
			return web.Fail(err)
		}
		stats[status] = count
	}

	return inertia.Render("Incidents/Index", inertia.Props{
		"incidents":  incidents,
		"filters":    filters,
		"stats":      stats,
		"severities": models.Severities,
		"statuses":   models.Statuses,
	})
}

func Create(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	aiTriage, err := feature.For(user).Active(r, features.AITriage)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Incidents/Create", inertia.Props{
		"severities": models.Severities,
		"categories": models.Categories,
		"aiTriage":   aiTriage,
	})
}

func Store(r *web.Request) *web.Response {
	team := teamctx.FromContext(r)
	user := models.CurrentUser(r)

	form, err := r.Validate[StoreIncident]()
	if err != nil {
		return web.Fail(err)
	}

	due := date.Now(r).Add(slaWindows[form.Severity])
	incident := models.Incident{
		TeamID:      team.ID,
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

	if err := actions.RecordActivity(r, &incident, user.ID, "created", "reported the incident"); err != nil {
		return web.Fail(err)
	}

	if err := event.Dispatch(r, events.IncidentOpened{
		IncidentID: incident.ID,
		Title:      incident.Title,
		Severity:   incident.Severity,
	}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Incident reported.")

	return web.RedirectRoute("incidents.show", "incident", incident.ID)
}

func Show(r *web.Request) *web.Response {
	incident, err := model.FromRoute[models.Incident](r, "incident")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ViewIncident(&incident)); err != nil {
		return web.Fail(err)
	}

	incident, err = model.Query[models.Incident]().
		With("user").
		With("assignee").
		Find(r, incident.ID)
	if err != nil {
		return web.Fail(err)
	}

	comments, err := model.Query[models.Comment]().
		Where("incident_id", "=", incident.ID).
		With("user").
		Oldest("created_at").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	activities, err := model.Query[models.Activity]().
		Where("incident_id", "=", incident.ID).
		With("user").
		Oldest("created_at").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	members, err := model.Query[models.TeamMember]().
		Where("team_id", "=", incident.TeamID).
		With("user").
		Oldest("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	role, _, err := models.MemberRole(r, incident.TeamID, user.ID)
	if err != nil {
		return web.Fail(err)
	}

	allowed := []string{}
	for _, status := range models.Statuses {
		if models.CanTransition(incident.Status, status) {
			allowed = append(allowed, status)
		}
	}

	return inertia.Render("Incidents/Show", inertia.Props{
		"incident":   inertia.Live(incident, events.IncidentUpdated{IncidentID: incident.ID}),
		"comments":   comments,
		"activities": activities,
		"members":    members,
		"canEdit":    user.ID == incident.UserID || role == models.RoleOwner || role == models.RoleAdmin,
		"canAssign":  user.ID == incident.UserID || role == models.RoleOwner || role == models.RoleAdmin,
		"allowed":    allowed,
	})
}

func Edit(r *web.Request) *web.Response {
	incident, err := model.FromRoute[models.Incident](r, "incident")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.UpdateIncident(&incident)); err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Incidents/Edit", inertia.Props{
		"incident":   incident,
		"severities": models.Severities,
		"categories": models.Categories,
	})
}

func Update(r *web.Request) *web.Response {
	incident, err := model.FromRoute[models.Incident](r, "incident")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.UpdateIncident(&incident)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UpdateIncident]()
	if err != nil {
		return web.Fail(err)
	}

	incident.Title = form.Title
	incident.Description = form.Description
	incident.Category = form.Category
	incident.Severity = form.Severity
	if err := model.Save(r, &incident); err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	if err := actions.RecordActivity(r, &incident, user.ID, "updated", "edited the incident details"); err != nil {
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

	inertia.Flash(r, "status", "Incident updated.")

	return web.RedirectRoute("incidents.show", "incident", incident.ID)
}

func Destroy(r *web.Request) *web.Response {
	incident, err := model.FromRoute[models.Incident](r, "incident")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.DeleteIncident(&incident)); err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &incident); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Incident deleted.")

	return web.RedirectRoute("dashboard")
}

func filter(teamID int64, filters Filters) *model.Builder[models.Incident] {
	query := model.Query[models.Incident]().Where("team_id", "=", teamID)
	if filters.Status != "" {
		query = query.Where("status", "=", filters.Status)
	}
	if filters.Severity != "" {
		query = query.Where("severity", "=", filters.Severity)
	}
	if filters.Search != "" {
		query = query.WhereRaw("lower(title) LIKE ?", "%"+strings.ToLower(filters.Search)+"%")
	}

	return query
}

func Summary(incident models.Incident) string {
	return fmt.Sprintf("#%d %s", incident.ID, incident.Title)
}
