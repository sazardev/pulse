package attachments

import (
	"bytes"
	"path"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type StoreAttachment struct {
	File *web.Upload `json:"file"`
}

func (f *StoreAttachment) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.File,
			rule.Required,
			rule.File,
			rule.Max(10240),
			rule.Mimes("pdf", "png", "jpg", "jpeg", "gif", "webp", "txt", "csv", "log", "json", "md", "zip"),
		),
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

	form, err := r.Validate[StoreAttachment]()
	if err != nil {
		return web.Fail(err)
	}

	stored, err := form.File.Store(r, storage.Use("public"), "attachments")
	if err != nil {
		return web.Fail(err)
	}

	attachment := models.Attachment{
		IncidentID: incident.ID,
		UserID:     models.CurrentUser(r).ID,
		Name:       safeName(form.File.Name),
		Path:       stored,
		Mime:       form.File.ContentType(),
		Size:       form.File.Size,
	}
	if err := model.Create(r, &attachment); err != nil {
		return web.Fail(err)
	}

	if err := actions.RecordActivity(r, &incident, attachment.UserID, "attached", "attached the file "+attachment.Name); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "File attached.")

	return web.RedirectRoute("incidents.show", "incident", incident.ID)
}

func Show(r *web.Request) *web.Response {
	attachment, err := model.FromRoute[models.Attachment](r, "attachment")
	if err != nil {
		return web.Fail(err)
	}

	incident, err := model.Find[models.Incident](r, attachment.IncidentID)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ViewIncident(&incident)); err != nil {
		return web.Fail(err)
	}

	content, err := storage.Use("public").Get(r, attachment.Path)
	if err != nil {
		return web.Fail(err)
	}

	return web.Attachment(attachment.Name, bytes.NewReader(content))
}

func Destroy(r *web.Request) *web.Response {
	attachment, err := model.FromRoute[models.Attachment](r, "attachment")
	if err != nil {
		return web.Fail(err)
	}

	incident, err := model.Find[models.Incident](r, attachment.IncidentID)
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	role, member, err := models.MemberRole(r, incident.TeamID, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	isManager := member && (role == models.RoleOwner || role == models.RoleAdmin)
	if attachment.UserID != user.ID && !isManager {
		return web.Abort(403)
	}

	_ = storage.Use("public").Delete(r, attachment.Path)
	if err := model.Delete(r, &attachment); err != nil {
		return web.Fail(err)
	}

	if err := actions.RecordActivity(r, &incident, user.ID, "detached", "removed the file "+attachment.Name); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Attachment removed.")

	return web.RedirectRoute("incidents.show", "incident", incident.ID)
}

// safeName keeps a user-supplied name usable in a Content-Disposition header.
func safeName(name string) string {
	name = path.Base(strings.ReplaceAll(name, "\\", "/"))
	name = strings.Map(func(char rune) rune {
		switch char {
		case '"', '\r', '\n':
			return -1
		}

		return char
	}, name)
	if name == "" || name == "." || name == ".." || name == "/" {
		return "attachment"
	}

	return name
}
