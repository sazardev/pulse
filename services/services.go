package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct {
	AppURL      string
	OnCallEmail string
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		AppURL:      env.String("APP_URL", "http://localhost:8000"),
		OnCallEmail: env.String("ON_CALL_EMAIL", "on-call@example.com"),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
