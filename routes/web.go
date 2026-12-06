package routes

import (
	"app/handlers/todo"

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
	route.Get("/todos", todo.Show).Name("todo")
	route.Post("/todos", todo.Store)

	route.Post("/logout", signout.Destroy).Name("logout")

	// --- API-маршруты (JSON) ---
	//route.Prefix("/api").Group(func(api *routing.Router) {
	//	apiGuest := api.Without(jwtauth.Authenticate{})
	//	apiGuest.Post("/todos", todo.Store).Name("api.todos")
	//})

	route.Fallback(notFound.Show)
}
