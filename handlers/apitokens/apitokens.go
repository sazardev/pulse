package apitokens

import (
	"crypto/sha256"
	"encoding/hex"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func User(r *web.Request) (*models.User, error) {
	token := r.BearerToken()
	if token == "" {
		return nil, nil
	}

	sum := sha256.Sum256([]byte(token))

	apiToken, err := model.Query[models.APIToken]().Where("token", "=", hex.EncodeToString(sum[:])).First(r)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, nil
		}

		return nil, err
	}

	now := date.Now(r)
	apiToken.LastUsedAt = &now
	if err := model.Save(r, &apiToken); err != nil {
		return nil, err
	}

	user, err := model.Find[models.User](r, apiToken.UserID)

	return auth.Found(&user, err)
}
