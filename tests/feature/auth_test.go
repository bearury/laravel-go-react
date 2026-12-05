package feature_test

import (
	"net/url"
	"testing"
	"time"

	"app/database/factories"
	"app/tests"
)

func TestSignUpCreatesTheUserAndSignsIn(t *testing.T) {
	client := tests.New(t)
	email := "new-user@example.com"

	client.Post("/signup", url.Values{
		"email":    {email},
		"password": {"password"},
	}).
		AssertRedirect("/").
		AssertCookiePresent("access_token").
		AssertCookiePresent("refresh_token")

	client.Get("/").
		AssertOK().
		AssertInertia("Main").
		AssertProp("auth.user.email", email)
}

func TestSignUpValidatesTheEmailAddress(t *testing.T) {
	client := tests.New(t)

	client.Post("/signup", url.Values{
		"email":    {"not-an-email"},
		"password": {"password"},
	}).AssertInvalid("email")

	client.AssertDatabaseEmpty("users")
}

func TestSignUpRejectsAnExistingEmail(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/signup", url.Values{
		"email":    {user.Email},
		"password": {"password"},
	}).AssertInvalid("email")

	client.AssertDatabaseCount("users", 1)
}

func TestSignInSignsAnExistingUserIn(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/signin", url.Values{
		"email":    {user.Email},
		"password": {"password"},
	}).
		AssertRedirect("/").
		AssertCookiePresent("access_token").
		AssertCookiePresent("refresh_token")

	client.Get("/").
		AssertOK().
		AssertInertia("Main").
		AssertProp("auth.user.email", user.Email)
}

func TestSignInRejectsAWrongPassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/signin", url.Values{
		"email":    {user.Email},
		"password": {"wrong-password"},
	}).AssertInvalid("email")

	client.Get("/").AssertRedirect("/signin")
}

func TestGuestsAreRedirectedToSignIn(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertRedirect("/signin")
	client.Get("/test").AssertRedirect("/signin")
}

func TestSignInAndSignUpPagesArePublic(t *testing.T) {
	client := tests.New(t)

	client.Get("/signin").AssertOK().AssertInertia("SignIn")
	client.Get("/signup").AssertOK().AssertInertia("SignUp")
}

func TestAnExpiredAccessTokenIsRefreshed(t *testing.T) {
	client := tests.New(t)
	email := "refresh@example.com"

	client.Post("/signup", url.Values{
		"email":    {email},
		"password": {"password"},
	}).AssertRedirect("/")

	client.Travel(16 * time.Minute)

	client.Get("/").
		AssertOK().
		AssertInertia("Main").
		AssertProp("auth.user.email", email)

	client.AssertDatabaseCount("refresh_tokens", 1)
}

func TestSignOutRevokesTheRefreshTokenAndClearsTheCookies(t *testing.T) {
	client := tests.New(t)

	client.Post("/signup", url.Values{
		"email":    {"sign-out@example.com"},
		"password": {"password"},
	}).AssertRedirect("/")

	client.Post("/logout", nil).
		AssertRedirect("/signin").
		AssertCookieExpired("access_token").
		AssertCookieExpired("refresh_token")

	client.Get("/").AssertRedirect("/signin")

	client.AssertDatabaseCount("refresh_tokens", 1)
}
