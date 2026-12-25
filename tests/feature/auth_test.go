package feature_test

import (
	"net/url"
	"testing"

	"app/database/factories"
	"app/tests"
)

func TestUsersCanLogInAndOut(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Get("/dashboard").AssertRedirect("/login")

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"wrong"}}).AssertInvalid("email")

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertRedirect("/dashboard").
		AssertAuthenticatedAs(&user).
		AssertInertia("Dashboard").
		AssertProp("auth.user.email", user.Email)

	client.Post("/logout", nil).AssertRedirect("/login").AssertGuest()
}
