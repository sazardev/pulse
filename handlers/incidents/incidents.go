package incidents

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/cache"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/feature"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/pagination"
	"go.laravel.com/search"
	"go.laravel.com/task"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/events"
	"app/features"
	"app/models"
	teamctx "app/support/teams"
)

type Filters struct {
	Status   string `json:"status"`
	Severity string `json:"severity"`
	Search   string `json:"search"`
	Tag      string `json:"tag" transform:"lowercase"`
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

	var incidents *pagination.Paginator[models.Incident]
	if filters.Search != "" {
		query := search.Query[models.Incident](filters.Search).WhereEq("team_id", team.ID)
		if filters.Status != "" {
			query = query.WhereEq("status", filters.Status)
		}
		if filters.Severity != "" {
			query = query.WhereEq("severity", filters.Severity)
		}

		incidents, err = query.Paginate(r, r.Page(9))
		if err != nil {
			return web.Fail(err)
		}

		userIDs := []int64{}
		for _, incident := range incidents.Items() {
			userIDs = append(userIDs, incident.UserID)
		}
		users, err := model.Query[models.User]().WhereIn("id", userIDs).Get(r)
		if err != nil {
			return web.Fail(err)
		}
		byID := map[int64]models.User{}
		for _, user := range users {
			byID[user.ID] = user
		}
		incidents = incidents.Map(func(incident models.Incident) models.Incident {
			if user, ok := byID[incident.UserID]; ok {
				found := user
				incident.User = &found
			}

			return incident
		})
	} else {
		incidents, err = Filtered(team.ID, filters).With("user").With("assignee").With("tags").Latest("created_at").Paginate(r, r.Page(9))
	}
	if err != nil {
		return web.Fail(err)
	}

	stats, err := cache.Remember(r, fmt.Sprintf("team:%d:incident-stats", team.ID), 30*time.Second, func(ctx context.Context) (map[string]int, error) {
		counts := make([]int, len(models.Statuses))
		fns := make([]func(context.Context) error, len(models.Statuses))
		for i, status := range models.Statuses {
			fns[i] = func(ctx context.Context) (err error) {
				counts[i], err = model.Query[models.Incident]().
					Where("team_id", "=", team.ID).
					Where("status", "=", status).
					Count(ctx)

				return err
			}
		}

		if err := task.Run(ctx, fns...); err != nil {
			return nil, err
		}

		result := map[string]int{}
		for i, status := range models.Statuses {
			result[status] = counts[i]
		}

		return result, nil
	})
	if err != nil {
		return web.Fail(err)
	}

	mttr, daily, err := analytics(r, team.ID)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Incidents/Index", inertia.Props{
		"incidents":  incidents,
		"filters":    filters,
		"stats":      stats,
		"mttr":       mttr,
		"daily":      daily,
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

	due := date.Now(r).Add(models.SLAWindow(form.Severity))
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
		With("duplicateOf").
		Find(r, incident.ID)
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{Title: incident.Number() + " · " + incident.Title})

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

	attachments, err := model.Query[models.Attachment]().
		Where("incident_id", "=", incident.ID).
		With("user").
		Oldest("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	watching, err := model.Query[models.IncidentWatcher]().
		Where("incident_id", "=", incident.ID).
		Where("user_id", "=", user.ID).
		Exists(r)
	if err != nil {
		return web.Fail(err)
	}

	watchers, err := model.Query[models.IncidentWatcher]().
		Where("incident_id", "=", incident.ID).
		Count(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Incidents/Show", inertia.Props{
		"incident":    inertia.Live(incident, events.IncidentUpdated{IncidentID: incident.ID}),
		"comments":    comments,
		"activities":  activities,
		"members":     members,
		"canEdit":     user.ID == incident.UserID || role == models.RoleOwner || role == models.RoleAdmin,
		"canAssign":   user.ID == incident.UserID || role == models.RoleOwner || role == models.RoleAdmin,
		"allowed":     allowed,
		"attachments": attachments,
		"watching":    watching,
		"watchers":    watchers,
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
	if incident.Severity != form.Severity {
		due := date.Now(r).Add(models.SLAWindow(form.Severity))
		incident.SLADueAt = &due
	}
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

func analytics(r *web.Request, teamID int64) (float64, []map[string]any, error) {
	resolved, err := model.Query[models.Incident]().
		Where("team_id", "=", teamID).
		WhereNotNull("resolved_at").
		Get(r)
	if err != nil {
		return 0, nil, err
	}

	var total time.Duration
	for _, incident := range resolved {
		total += incident.ResolvedAt.Sub(incident.CreatedAt)
	}
	mttr := 0.0
	if len(resolved) > 0 {
		mttr = total.Hours() / float64(len(resolved))
	}

	now := date.Now(r)
	start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()).AddDate(0, 0, -13)
	recent, err := model.Query[models.Incident]().
		Where("team_id", "=", teamID).
		Where("created_at", ">=", start).
		Get(r)
	if err != nil {
		return 0, nil, err
	}

	counts := map[string]int{}
	for _, incident := range recent {
		counts[incident.CreatedAt.Format("2006-01-02")]++
	}

	daily := make([]map[string]any, 0, 14)
	for i := 0; i < 14; i++ {
		day := start.AddDate(0, 0, i).Format("2006-01-02")
		daily = append(daily, map[string]any{"day": day, "count": counts[day]})
	}

	return mttr, daily, nil
}

// Filtered builds the incident query shared by the dashboard and the CSV export.
func Filtered(teamID int64, filters Filters) *model.Builder[models.Incident] {
	query := model.Query[models.Incident]().Where("team_id", "=", teamID)
	if filters.Status != "" {
		query = query.Where("status", "=", filters.Status)
	}
	if filters.Severity != "" {
		query = query.Where("severity", "=", filters.Severity)
	}
	if filters.Tag != "" {
		query = query.WhereIn("id", db.Table("incident_tags").Select("incident_id").Where("tag", "=", filters.Tag))
	}

	return query
}
