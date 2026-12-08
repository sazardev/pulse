package settings

import (
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type UpdateProfile struct {
	Name     string `json:"name"`
	Email    string `json:"email" transform:"lowercase"`
	Username string `json:"username" transform:"lowercase"`
}

func (f *UpdateProfile) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Username, rule.Required, rule.Min(3), rule.Max(30), rule.Regex(`^[a-z0-9_.-]+$`)),
	)
}

func Profile(r *web.Request) *web.Response {
	return inertia.Render("Settings/Profile", inertia.Props{
		"user": models.CurrentUser(r),
	})
}

func UpdateProfileHandler(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	form, err := r.Validate[UpdateProfile]()
	if err != nil {
		return web.Fail(err)
	}

	taken, err := model.Query[models.User]().
		Where("email", "=", form.Email).
		Where("id", "!=", user.ID).
		Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if taken {
		return web.Invalid("email", "This email is already taken.")
	}

	usernameTaken, err := model.Query[models.User]().
		Where("username", "=", form.Username).
		Where("id", "!=", user.ID).
		Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if usernameTaken {
		return web.Invalid("username", "This username is already taken.")
	}

	emailChanged := user.Email != form.Email
	user.Name = form.Name
	user.Email = form.Email
	user.Username = &form.Username
	if emailChanged {
		user.EmailVerifiedAt = nil
	}
	if err := model.Save(r, user); err != nil {
		if db.IsUniqueViolation(err) {
			return web.Invalid("email", "That email or username is already taken.")
		}

		return web.Fail(err)
	}

	if emailChanged {
		if err := auth.SendVerificationLink(r, user); err != nil {
			return web.Fail(err)
		}
	}

	inertia.Flash(r, "status", "Profile updated.")

	return web.Back()
}

type UpdateAvatar struct {
	Avatar *web.Upload `json:"avatar"`
}

func (f *UpdateAvatar) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Avatar, rule.Required, rule.Image, rule.Max(2048)),
	)
}

func UpdateAvatarHandler(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	form, err := r.Validate[UpdateAvatar]()
	if err != nil {
		return web.Fail(err)
	}

	path, err := form.Avatar.Store(r, storage.Use("public"), "avatars")
	if err != nil {
		return web.Fail(err)
	}

	previous := user.AvatarPath
	user.AvatarPath = &path
	if err := model.Save(r, user); err != nil {
		return web.Fail(err)
	}

	if previous != nil && *previous != path {
		_ = storage.Use("public").Delete(r, *previous)
	}

	inertia.Flash(r, "status", "Avatar updated.")

	return web.Back()
}

func DestroyAvatarHandler(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	if user.AvatarPath != nil {
		_ = storage.Use("public").Delete(r, *user.AvatarPath)
		user.AvatarPath = nil
		if err := model.Save(r, user); err != nil {
			return web.Fail(err)
		}
	}

	inertia.Flash(r, "status", "Avatar removed.")

	return web.Back()
}

type UpdateNotifications struct {
	Mentions    bool `json:"mentions"`
	Assignments bool `json:"assignments"`
	Comments    bool `json:"comments"`
}

func UpdateNotificationsHandler(r *web.Request) *web.Response {
	form, err := r.Validate[UpdateNotifications]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	user.NotifyMentions = form.Mentions
	user.NotifyAssigned = form.Assignments
	user.NotifyComments = form.Comments
	if err := model.Save(r, user); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Notification preferences updated.")

	return web.Back()
}

type UpdatePassword struct {
	CurrentPassword string `json:"current_password"`
	Password        string `json:"password"`
}

func (f *UpdatePassword) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CurrentPassword, rule.Required, auth.CurrentPassword),
		rule.Field(&f.Password, rule.Required, rule.Password, hash.Password, rule.Confirmed),
	)
}

func Security(r *web.Request) *web.Response {
	return inertia.Render("Settings/Security", inertia.Props{
		"user": models.CurrentUser(r),
	})
}

func UpdatePasswordHandler(r *web.Request) *web.Response {
	form, err := r.Validate[UpdatePassword]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.UpdatePassword(r, form.Password); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Password updated. Other devices were logged out.")

	return web.Back()
}

type DestroySessions struct {
	Password string `json:"password"`
}

func (f *DestroySessions) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Password, rule.Required, auth.CurrentPassword),
	)
}

func DestroySessionsHandler(r *web.Request) *web.Response {
	form, err := r.Validate[DestroySessions]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.UpdatePassword(r, form.Password); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "You're logged out on your other devices.")

	return web.Back()
}

type DestroyAccount struct {
	Password string `json:"password"`
}

func (f *DestroyAccount) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Password, rule.Required, auth.CurrentPassword),
	)
}

func DestroyAccountHandler(r *web.Request) *web.Response {
	if _, err := r.Validate[DestroyAccount](); err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)

	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, user); err != nil {
		return web.Fail(err)
	}

	inertia.ClearHistory(r)

	return web.Redirect("/login")
}
