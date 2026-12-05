package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/tokens"
)

type Services struct {
	Tokens *tokens.Manager
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		Tokens: tokens.NewManager(env),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
