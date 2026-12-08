package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/hash"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestUsersCanUpdateTheirProfile(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).From("/settings/profile").Put("/settings/profile", url.Values{
		"name":     {"New Name"},
		"email":    {"new@example.com"},
		"username": {"new-handle"},
	}).AssertRedirectBack()

	client.AssertDatabaseHas("users", map[string]any{
		"id": user.ID, "name": "New Name", "email": "new@example.com", "username": "new-handle",
	})
}

func TestChangingEmailClearsVerification(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).From("/settings/profile").Put("/settings/profile", url.Values{
		"name":     {user.Name},
		"email":    {"another@example.com"},
		"username": {"handle"},
	}).AssertRedirectBack()

	updated, err := model.Find[models.User](client.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.EmailVerifiedAt != nil {
		t.Error("expected the email verification to be cleared")
	}
}

func TestProfileEmailMustBeUnique(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	taken := client.Create(factories.User)

	client.ActingAs(&user).From("/settings/profile").Put("/settings/profile", url.Values{
		"name":     {user.Name},
		"email":    {taken.Email},
		"username": {"handle"},
	}).AssertRedirectBackWithErrors("email")
}

func TestProfileUsernameMustBeUnique(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(user *models.User) { user.Username = new("one") })
	client.Create(factories.User, func(other *models.User) { other.Username = new("two") })

	client.ActingAs(&user).From("/settings/profile").Put("/settings/profile", url.Values{
		"name":     {user.Name},
		"email":    {user.Email},
		"username": {"two"},
	}).AssertRedirectBackWithErrors("username")
}

func TestUsersCanUploadAnAvatar(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	user := client.Create(factories.User)

	client.ActingAs(&user).From("/settings/profile").
		Upload("/settings/avatar", nil, webtest.FakeImage("avatar", "me.png", 64, 64)).
		AssertRedirectBack()

	updated, err := model.Find[models.User](client.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.AvatarPath == nil {
		t.Fatal("expected an avatar path to be stored")
	}
	client.Disk("public").AssertExists(*updated.AvatarPath)
}

func TestAvatarMustBeAnImage(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	user := client.Create(factories.User)

	client.ActingAs(&user).From("/settings/profile").
		Upload("/settings/avatar", nil, webtest.FakeFile("avatar", "notes.pdf", 1000)).
		AssertRedirectBackWithErrors("avatar")
}

func TestUsersCanRemoveTheirAvatar(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	user := client.Create(factories.User, func(user *models.User) {
		user.AvatarPath = new("avatars/old.png")
	})

	client.ActingAs(&user).From("/settings/profile").Delete("/settings/avatar").AssertRedirectBack()

	updated, err := model.Find[models.User](client.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.AvatarPath != nil {
		t.Error("expected the avatar path to be cleared")
	}
}

func TestMentionsNotifyTeammates(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User, func(user *models.User) { user.Username = new("boss") })
	team := tests.Team(client, owner, models.RoleOwner)
	member := client.Create(factories.User, func(user *models.User) { user.Username = new("ada") })
	tests.Join(client, team, member, models.RoleMember)
	incident := tests.Incident(client, team, owner)

	client.ActingAs(&member).Post(client.Route("comments.store", "incident", incident.ID), url.Values{
		"body": {"@Boss please take a look"},
	}).AssertRedirectToRoute("incidents.show", "incident", incident.ID)

	client.AssertDatabaseHas("user_notifications", map[string]any{"user_id": owner.ID, "type": "mention"})
}

func TestUsersCanChangeTheirPassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).From("/settings/security").Put("/settings/password", url.Values{
		"current_password":      {"password"},
		"password":              {"brand-new-password"},
		"password_confirmation": {"brand-new-password"},
	}).AssertRedirectBack()

	updated, err := model.Find[models.User](client.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !hash.Check("brand-new-password", updated.Password) {
		t.Error("expected the new password to be stored")
	}
}

func TestChangingPasswordRequiresTheCurrentOne(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	before := user.Password

	client.ActingAs(&user).From("/settings/security").Put("/settings/password", url.Values{
		"current_password":      {"wrong-password"},
		"password":              {"brand-new-password"},
		"password_confirmation": {"brand-new-password"},
	}).AssertRedirectBackWithErrors("current_password")

	updated, err := model.Find[models.User](client.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Password != before {
		t.Error("expected the password to be unchanged")
	}
}

func TestUsersCanLogOutOtherDevices(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).From("/settings/security").DeleteJSON("/settings/sessions", map[string]string{
		"password": "password",
	}).AssertRedirectBack()
}

func TestUsersCanDeleteTheirAccount(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).DeleteJSON("/settings/account", map[string]string{
		"password": "password",
	}).AssertRedirect("/login")

	client.AssertDatabaseMissing("users", map[string]any{"id": user.ID})
}

func TestReuploadingAnAvatarKeepsTheFile(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	user := client.Create(factories.User)

	for range 2 {
		client.ActingAs(&user).From("/settings/profile").
			Upload("/settings/avatar", nil, webtest.FakeImage("avatar", "me.png", 64, 64)).
			AssertRedirectBack()
	}

	updated, err := model.Find[models.User](client.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.AvatarPath == nil {
		t.Fatal("expected an avatar path")
	}
	client.Disk("public").AssertExists(*updated.AvatarPath)
}
