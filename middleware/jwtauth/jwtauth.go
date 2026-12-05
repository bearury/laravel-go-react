// Package jwtauth authenticates web requests with the access token cookie and
// falls back to the refresh token when the access token has expired.
package jwtauth

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/models"
	"app/services"
	"app/tokens"
)

type Authenticate struct{}

func (Authenticate) Handle(r *web.Request, next web.Next) *web.Response {
	manager := services.From(r).Tokens

	if raw := r.CookieValue(tokens.AccessCookie); raw != "" {
		user, err := manager.UserFromAccess(r, raw)
		if err != nil {
			return web.Fail(err)
		}
		if user != nil {
			return next(signedIn(r, user))
		}
	}

	if raw := r.CookieValue(tokens.RefreshCookie); raw != "" {
		user, pair, err := manager.Refresh(r, raw)
		if err != nil {
			return web.Fail(err)
		}
		if user != nil {
			res := next(signedIn(r, user))
			manager.SetAccessCookie(res, pair)

			return res
		}
	}

	res := web.Fail(auth.ErrUnauthenticated)
	manager.ClearCookies(res)

	return res
}

func signedIn(r *web.Request, user *models.User) *web.Request {
	return r.WithContext(auth.WithUser(r.Context(), user))
}
