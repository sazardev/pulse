package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestUsersCanCreateAndRevokeTokens(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).From("/settings/tokens").Post("/settings/tokens", url.Values{"name": {"CI deploy"}}).AssertRedirectBack()
	client.AssertDatabaseHas("api_tokens", map[string]any{"user_id": user.ID, "name": "CI deploy"})

	token, err := model.Query[models.APIToken]().Where("user_id", "=", user.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&user).From("/settings/tokens").Delete(client.Route("tokens.destroy", "token", token.ID)).AssertRedirectBack()
	client.AssertDatabaseMissing("api_tokens", map[string]any{"id": token.ID})
}

func TestUsersCannotRevokeOthersTokens(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	other := client.Create(factories.User)
	token := tests.APIToken(t, client, other, "someone-elses-token")

	client.ActingAs(&user).Delete(client.Route("tokens.destroy", "token", token.ID)).AssertStatus(404)

	client.AssertDatabaseHas("api_tokens", map[string]any{"id": token.ID})
}
