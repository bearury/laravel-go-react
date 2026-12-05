package feature_test

import (
	"net/url"
	"testing"

	"app/tests"
)

func TestTheWelcomePageRendersForSignedInUsers(t *testing.T) {
	client := tests.New(t)
	email := "home@example.com"

	client.Post("/signup", url.Values{
		"email":    {email},
		"password": {"password"},
	}).AssertRedirect("/")

	client.Get("/").
		AssertOK().
		AssertInertia("Main").
		AssertProp("auth.user.email", email)
}
