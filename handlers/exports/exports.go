package exports

import (
	"encoding/csv"
	"strings"
	"time"

	"go.laravel.com/web"

	"app/handlers/incidents"
	teamctx "app/support/teams"
)

// Show downloads the team's incidents (with the dashboard filters) as CSV.
func Show(r *web.Request) *web.Response {
	team := teamctx.FromContext(r)

	filters, err := r.Query[incidents.Filters]()
	if err != nil {
		return web.Fail(err)
	}

	rows, err := incidents.Filtered(team.ID, filters).
		With("user").
		With("assignee").
		Latest("created_at").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	var out strings.Builder
	writer := csv.NewWriter(&out)
	_ = writer.Write([]string{"number", "title", "status", "severity", "category", "reporter", "assignee", "sla_due_at", "created_at", "resolved_at"})

	for _, incident := range rows {
		reporter, assignee := "", ""
		if incident.User != nil {
			reporter = incident.User.Email
		}
		if incident.Assignee != nil {
			assignee = incident.Assignee.Email
		}

		_ = writer.Write([]string{
			incident.Number(),
			incident.Title,
			incident.Status,
			incident.Severity,
			incident.Category,
			reporter,
			assignee,
			timeString(incident.SLADueAt),
			incident.CreatedAt.Format("2006-01-02 15:04:05"),
			timeString(incident.ResolvedAt),
		})
	}
	writer.Flush()

	return web.Attachment("incidents.csv", strings.NewReader(out.String()))
}

func timeString(value *time.Time) string {
	if value == nil {
		return ""
	}

	return value.Format("2006-01-02 15:04:05")
}
