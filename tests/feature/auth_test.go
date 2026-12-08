package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/mail"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTheLandingPageRendersForGuests(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertOK().AssertInertia("Landing")
}

func TestGuestsAreRedirectedToLogin(t *testing.T) {
	client := tests.New(t)

	client.Get("/app").AssertRedirect("/login")
	client.Get("/incidents/create").AssertRedirect("/login")
}

func TestTheDashboardRendersForAuthenticatedUsers(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	tests.Team(client, user, models.RoleOwner)

	client.ActingAs(&user).Get("/app").AssertOK().AssertInertia("Incidents/Index")
}

func TestUsersWithoutATeamAreSentToOnboarding(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/app").AssertRedirect("/teams/create")
}

func TestNotOnboardedUsersAreSentToOnboarding(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.NotOnboarded))

	client.ActingAs(&user).Get("/app").AssertRedirect("/onboarding")
	client.ActingAs(&user).Get("/onboarding").AssertOK().AssertInertia("Onboarding/Show")
}

func TestOnboardingCanBeCompleted(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.NotOnboarded))
	tests.Team(client, user, models.RoleOwner)

	client.ActingAs(&user).Post("/onboarding", url.Values{}).AssertRedirect("/app")

	updated, err := model.Find[models.User](client.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.OnboardedAt == nil {
		t.Error("expected the user to be marked as onboarded")
	}
}

func TestUsersCanLogIn(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{
		"email":    {user.Email},
		"password": {"password"},
	}).AssertRedirect("/app")

	client.Get("/login").AssertRedirect("/app")
}

func TestWrongCredentialsAreRejected(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.From("/login").Post("/login", url.Values{
		"email":    {user.Email},
		"password": {"wrong-password"},
	}).AssertRedirectBackWithErrors("email")

	client.Get("/app").AssertRedirect("/login")
}

func TestUsersCanRegister(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)

	client.Post("/register", url.Values{
		"name":                  {"Ada Lovelace"},
		"email":                 {"ada@example.com"},
		"password":              {"secret-password1"},
		"password_confirmation": {"secret-password1"},
	}).AssertRedirect("/onboarding")

	client.AssertDatabaseHas("users", map[string]any{"email": "ada@example.com", "username": "adalovelace"})
	emails.AssertQueued(func(_ auth.VerificationEmail, _ mail.QueuedEmail) bool { return true })
}

func TestRegistrationIsRateLimited(t *testing.T) {
	client := tests.New(t)

	for range 5 {
		client.From("/register").Post("/register", url.Values{
			"name":     {"Spam"},
			"email":    {"not-an-email"},
			"password": {"short"},
		}).AssertRedirectBack()
	}

	client.From("/register").Post("/register", url.Values{
		"name":     {"Spam"},
		"email":    {"not-an-email"},
		"password": {"short"},
	}).AssertRedirectBackWithErrors("email")
}

func TestUsernamesAreMadeUnique(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.User, func(user *models.User) {
		user.Username = new("ada")
	})

	client.Post("/register", url.Values{
		"name":                  {"Ada"},
		"email":                 {"ada2@example.com"},
		"password":              {"secret-password1"},
		"password_confirmation": {"secret-password1"},
	}).AssertRedirect("/onboarding")

	client.AssertDatabaseHas("users", map[string]any{"email": "ada2@example.com", "username": "ada2"})
}

func TestUsersCanLogOut(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Post("/logout", url.Values{}).AssertRedirect("/login")
	client.Get("/app").AssertRedirect("/login")
}

func TestOnboardingRequiresATeam(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.NotOnboarded))

	client.ActingAs(&user).From("/onboarding").Post("/onboarding", url.Values{}).
		AssertRedirectBackWithErrors("team")
}

func TestEmailsAreNormalized(t *testing.T) {
	client := tests.New(t)

	client.Post("/register", url.Values{
		"name":                  {"Case Test"},
		"email":                 {"Mixed.Case@Example.com"},
		"password":              {"secret-password1"},
		"password_confirmation": {"secret-password1"},
	}).AssertRedirect("/onboarding")

	client.AssertDatabaseHas("users", map[string]any{"email": "mixed.case@example.com"})
}
