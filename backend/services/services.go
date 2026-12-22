package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"github.com/chof64/eve-wingman/shared/esi"
)

type Services struct {
	ESI *esi.Client
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		ESI: esi.NewClient(env.String("EVE_ESI_BASE", esi.DefaultBase)),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
