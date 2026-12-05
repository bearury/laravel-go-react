package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"app/handlers/home"
	"app/handlers/notFound"
	"app/handlers/signin"
	"app/handlers/signout"
	"app/handlers/signup"
	"app/middleware/jwtauth"
)

func Web(route *routing.Router, cfg *config.Config) {
	guest := route.Without(jwtauth.Authenticate{})
	guest.Get("/signin", signin.Create).Name("login")
	guest.Post("/signin", signin.Store)
	guest.Get("/signup", signup.Create).Name("signup")
	guest.Post("/signup", signup.Store)

	route.Get("/", home.Show).Name("home")

	route.Post("/logout", signout.Destroy).Name("logout")

	route.Fallback(notFound.Show)
}
