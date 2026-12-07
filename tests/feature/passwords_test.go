package feature_test

import (
	"net/url"
	"path"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestUsersCanResetTheirPassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	emails := mailtest.New(client)

	client.From("/login").Post("/forgot-password", url.Values{"email": {user.Email}}).AssertRedirectBack()

	resetLinks := emails.Queued[auth.ResetPasswordEmail]()
	if len(resetLinks) != 1 {
		t.Fatalf("expected one reset email, got %d", len(resetLinks))
	}
	link, err := url.Parse(resetLinks[0].Mailable.URL)
	if err != nil {
		t.Fatal(err)
	}
	token := path.Base(link.Path)

	client.From("/login").Post("/reset-password", url.Values{
		"token":                 {token},
		"email":                 {user.Email},
		"password":              {"new-password-123"},
		"password_confirmation": {"new-password-123"},
	}).AssertRedirect("/")

	updated, err := model.Find[models.User](client.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !hash.Check("new-password-123", updated.Password) {
		t.Error("expected the new password to be stored")
	}
}

func TestResetRejectsAnInvalidToken(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.From("/login").Post("/reset-password", url.Values{
		"token":                 {"made-up-token"},
		"email":                 {user.Email},
		"password":              {"new-password-123"},
		"password_confirmation": {"new-password-123"},
	}).AssertRedirectBackWithErrors("email")
}
