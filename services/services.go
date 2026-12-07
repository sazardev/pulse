package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct {
	AppURL          string
	OnCallEmail     string
	OnCallPhone     string
	AlertWebhookURL string
	SlackWebhookURL string
	SocialProviders []string
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		AppURL:          env.String("APP_URL", "http://localhost:8000"),
		OnCallEmail:     env.String("ON_CALL_EMAIL", "on-call@example.com"),
		OnCallPhone:     env.String("ON_CALL_PHONE", ""),
		AlertWebhookURL: env.String("ALERT_WEBHOOK_URL", ""),
		SlackWebhookURL: env.String("SLACK_WEBHOOK_URL", ""),
		SocialProviders: socialProviders(env),
	}
}

func socialProviders(env *config.Env) []string {
	providers := []string{}
	for _, provider := range []struct {
		name   string
		id     string
		secret string
	}{
		{"google", "GOOGLE_CLIENT_ID", "GOOGLE_CLIENT_SECRET"},
		{"github", "GITHUB_CLIENT_ID", "GITHUB_CLIENT_SECRET"},
		{"microsoft", "MICROSOFT_CLIENT_ID", "MICROSOFT_CLIENT_SECRET"},
	} {
		if env.String(provider.id, "") != "" && env.String(provider.secret, "") != "" {
			providers = append(providers, provider.name)
		}
	}

	return providers
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
