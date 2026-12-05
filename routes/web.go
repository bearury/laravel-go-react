package routes

import (
	"app/handlers/notFound"
	"app/handlers/test"
	"app/handlers/welcome"

	"go.laravel.com/config"
	"go.laravel.com/routing"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show)
	route.Get("/test", test.Show)

	route.Fallback(notFound.Show)
}
