package sociallogin

import (
	"cmp"
	"context"
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/auth/social"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/str"
	"go.laravel.com/web"

	"app/models"
)

func Redirect(r *web.Request) *web.Response {
	return social.Redirect(r, social.Provider(r.PathValue("provider")))
}

func Callback(r *web.Request) *web.Response {
	profile, err := social.User(r, social.Provider(r.PathValue("provider")))
	if err != nil {
		return web.Fail(err)
	}

	user, err := findOrCreateUser(r, profile)
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		inertia.Flash(r, "status", "We couldn't confirm your email address.")

		return web.Redirect("/login")
	}

	if err := auth.Login(r, user, true); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/app")
}

func findOrCreateUser(r *web.Request, profile *social.Profile) (*models.User, error) {
	user, err := model.Query[models.User]().
		Where("provider", "=", string(profile.Provider)).
		Where("provider_id", "=", profile.ID).
		First(r)
	if err == nil {
		return &user, nil
	}
	if !db.IsNotFound(err) {
		return nil, err
	}

	email := profile.VerifiedEmail()
	if email == "" {
		return nil, nil
	}

	user, err = model.Query[models.User]().Where("email", "=", email).First(r)
	if err == nil {
		provider := string(profile.Provider)
		user.Provider = &provider
		user.ProviderID = &profile.ID

		return &user, model.Save(r, &user)
	}
	if !db.IsNotFound(err) {
		return nil, err
	}

	password, err := hash.Make(r, str.Random(32))
	if err != nil {
		return nil, err
	}

	username, err := uniqueUsername(r, cmp.Or(profile.Name, email))
	if err != nil {
		return nil, err
	}

	provider := string(profile.Provider)
	newUser := models.User{
		Name:       cmp.Or(profile.Name, email),
		Email:      email,
		Username:   &username,
		Password:   password,
		Provider:   &provider,
		ProviderID: &profile.ID,
	}
	if err := model.Create(r, &newUser); err != nil {
		return nil, err
	}

	return &newUser, nil
}

func uniqueUsername(ctx context.Context, name string) (string, error) {
	base := ""
	for _, char := range name {
		switch {
		case char >= 'a' && char <= 'z', char >= '0' && char <= '9', char == '_', char == '.', char == '-':
			base += string(char)
		case char >= 'A' && char <= 'Z':
			base += string(char + 32)
		}
		if len(base) == 20 {
			break
		}
	}
	if base == "" {
		base = "user"
	}

	for i := 1; i < 100; i++ {
		candidate := base
		if i > 1 {
			candidate = base + str.Random(3)
		}

		taken, err := model.Query[models.User]().Where("username", "=", candidate).Exists(ctx)
		if err != nil {
			return "", err
		}
		if !taken {
			return candidate, nil
		}
	}

	return "", errors.New("could not find a free username")
}
