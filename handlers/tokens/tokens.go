package tokens

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type StoreToken struct {
	Name string `json:"name"`
}

func (f *StoreToken) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(60)),
	)
}

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	tokens, err := model.Query[models.APIToken]().
		Where("user_id", "=", user.ID).
		Latest("created_at").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Settings/Tokens", inertia.Props{
		"tokens": tokens,
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreToken]()
	if err != nil {
		return web.Fail(err)
	}

	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return web.Fail(err)
	}

	token := base64.RawURLEncoding.EncodeToString(raw)
	sum := sha256.Sum256([]byte(token))

	apiToken := models.APIToken{
		UserID: models.CurrentUser(r).ID,
		Name:   form.Name,
		Token:  hex.EncodeToString(sum[:]),
	}
	if err := model.Create(r, &apiToken); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "token", token)

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	token, err := model.FromRoute[models.APIToken](r, "token")
	if err != nil {
		return web.Fail(err)
	}
	if token.UserID != models.CurrentUser(r).ID {
		return web.Abort(404)
	}

	if err := model.Delete(r, &token); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Token revoked.")

	return web.Back()
}
