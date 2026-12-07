package feature_test

import (
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/auth/social"
	"go.laravel.com/laraveltest"
	"go.laravel.com/slack"
	"go.laravel.com/slacktest"

	"app/database/factories"
	"app/models"
	"app/services"
	"app/tests"
)

func TestSlackIsNotifiedWhenConfigured(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	tests.Team(client, user, models.RoleOwner)
	services.From(client.Context()).SlackWebhookURL = "https://hooks.slack.test/services/T000/B000/xxxx"
	slackFake := slacktest.New(client)

	client.ActingAs(&user).Post("/incidents", url.Values{
		"title":       {"Slack alert"},
		"description": {"Notify the channel."},
		"category":    {"outage"},
		"severity":    {models.SeverityHigh},
	}).AssertRedirectContains("/incidents/")

	slackFake.AssertSent(func(post slack.Post) bool {
		return strings.Contains(string(post.Message.Text), "Slack alert")
	})
}

func TestSlackIsSkippedWithoutAWebhook(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	tests.Team(client, user, models.RoleOwner)
	slackFake := slacktest.New(client)

	client.ActingAs(&user).Post("/incidents", url.Values{
		"title":       {"No slack"},
		"description": {"Nothing to send."},
		"category":    {"general"},
		"severity":    {models.SeverityLow},
	}).AssertRedirectContains("/incidents/")

	slackFake.AssertNothingSent()
}

func TestSocialLoginCreatesAndLogsInUsers(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"GOOGLE_CLIENT_ID":     "google-client",
		"GOOGLE_CLIENT_SECRET": "google-secret",
	}))
	client = client.FakeSocial(social.Provider("google"), &social.Profile{
		Provider:      social.Provider("google"),
		ID:            "google-123",
		Name:          "Ada Lovelace",
		Email:         "ada@social.test",
		EmailVerified: true,
	})

	client.Get("/auth/google/redirect").AssertStatus(302)
	client.Get("/auth/google/callback").AssertRedirect("/app")

	client.AssertDatabaseHas("users", map[string]any{
		"email":       "ada@social.test",
		"provider":    "google",
		"provider_id": "google-123",
	})
}

func TestSocialLoginLinksExistingAccounts(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"GITHUB_CLIENT_ID":     "github-client",
		"GITHUB_CLIENT_SECRET": "github-secret",
	}))
	user := client.Create(factories.User, func(user *models.User) {
		user.Email = "existing@social.test"
	})
	client = client.FakeSocial(social.Provider("github"), &social.Profile{
		Provider:      social.Provider("github"),
		ID:            "github-9",
		Name:          user.Name,
		Email:         "existing@social.test",
		EmailVerified: true,
	})

	client.Get("/auth/github/redirect").AssertStatus(302)
	client.Get("/auth/github/callback").AssertRedirect("/app")

	client.AssertDatabaseHas("users", map[string]any{"id": user.ID, "provider": "github", "provider_id": "github-9"})
	client.AssertDatabaseCount("users", 1)
}
