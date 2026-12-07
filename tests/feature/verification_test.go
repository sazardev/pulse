package feature_test

import (
	"crypto/sha1"
	"encoding/hex"
	"testing"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestUnverifiedUsersAreSentToTheVerificationNotice(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.Unverified))

	client.ActingAs(&user).Get("/email/verify").AssertOK().AssertInertia("Auth/VerifyEmail")
}

func TestUsersCanVerifyTheirEmail(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.Unverified))

	link := client.SignedRoute("verification.verify", "id", user.ID, "hash", emailHash(user.Email))

	client.ActingAs(&user).Get(link).AssertRedirect("/")

	updated, err := model.Find[models.User](client.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.EmailVerifiedAt == nil {
		t.Error("expected the email to be verified")
	}
}

func TestVerificationLinksAreBoundToTheUser(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.Unverified))
	other := client.Create(factories.User.State(factories.Unverified))

	link := client.SignedRoute("verification.verify", "id", other.ID, "hash", emailHash(other.Email))

	client.ActingAs(&user).Get(link).AssertStatus(403)
}

func emailHash(email string) string {
	sum := sha1.Sum([]byte(email))

	return hex.EncodeToString(sum[:])
}
