package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/tests"
)

func TestCreateAdmin(t *testing.T) {
	client := tests.New(t)
	create := func(password, confirmation string) *laraveltest.CommandResult {
		return client.Command("user:create-admin",
			laraveltest.Answer("Name", "Game Master"),
			laraveltest.Answer("Email", "GM@example.com"),
			laraveltest.Answer("Password", password),
			laraveltest.Answer("Confirm password", confirmation),
		)
	}
	create("valid password", "different").AssertFailed()
	create("short", "short").AssertFailed()
	create("first password", "first password").AssertSuccessful()
	create("another password", "another password").AssertFailed()
	client.Post("/login", url.Values{"email": {"gm@example.com"}, "password": {"first password"}}).
		AssertRedirect("/dashboard")
	client.Get("/admin/users").AssertOK()
}

func TestLoginRedirectTrustsOnlyLocalProxy(t *testing.T) {
	client := tests.New(t).WithoutRedirects().WithHeader("X-Forwarded-Proto", "https")
	client.WithIP("127.0.0.1").Get("/dashboard").AssertHeaderContains("Location", "https://")
	client.WithIP("::1").Get("/dashboard").AssertHeaderContains("Location", "https://")
	client.WithIP("203.0.113.7").Get("/dashboard").AssertHeaderContains("Location", "http://")
}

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
