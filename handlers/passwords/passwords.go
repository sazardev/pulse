package passwords

import (
	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type ForgotPassword struct {
	Email string `json:"email"`
}

func (f *ForgotPassword) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Email, rule.Required, rule.Email))
}

type NewPassword struct {
	Token    string `json:"token"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (f *NewPassword) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Token, rule.Required),
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required, rule.Password, hash.Password, rule.Confirmed),
	)
}

func ShowForgotPassword(r *web.Request) *web.Response {
	return inertia.Render("Auth/ForgotPassword", inertia.Props{})
}

func SendResetLink(r *web.Request) *web.Response {
	form, err := r.Validate[ForgotPassword]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.SendResetLink[models.User](r, form.Email); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "If that email has an account, we've sent it a reset link.")

	return web.Back()
}

func ShowResetPassword(r *web.Request) *web.Response {
	return inertia.Render("Auth/ResetPassword", inertia.Props{
		"token": r.PathValue("token"),
		"email": r.URL.Query().Get("email"),
	})
}

func ResetPassword(r *web.Request) *web.Response {
	form, err := r.Validate[NewPassword]()
	if err != nil {
		return web.Fail(err)
	}

	user, err := auth.ResetPassword[models.User](r, form.Email, form.Token, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Login(r, user, false); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Your password has been reset.")

	return web.Redirect("/")
}
