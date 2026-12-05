package home

import (
	laravel "go.laravel.com"
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

type RouteItem struct {
	Path string `json:"path"`
	Name string `json:"name"`
}

func Show(r *web.Request) *web.Response {

	routes := []RouteItem{
		{Path: "/", Name: "Home"},
		{Path: "todos", Name: "Todos"},
	}

	return inertia.Render("Home", inertia.Props{"laravelVersion": laravel.Version, "routes": routes})
}
