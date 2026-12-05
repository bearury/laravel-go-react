package signout

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/services"
	"app/tokens"
)

func Destroy(r *web.Request) *web.Response {
	manager := services.From(r).Tokens

	if err := manager.Revoke(r, r.CookieValue(tokens.RefreshCookie)); err != nil {
		return web.Fail(err)
	}

	inertia.ClearHistory(r)

	res := web.RedirectRoute("login")
	manager.ClearCookies(res)

	return res
}
