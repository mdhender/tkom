package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/factory"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestAdminCanImpersonateAndStopImpersonating(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))
	player := client.Create(factories.User)
	logIn(client, &admin)

	client.Post(client.Route("admin.users.impersonation.store", &player), nil).
		AssertRedirect("/dashboard").
		AssertAuthenticatedAs(&player).
		AssertProp("auth.user.email", player.Email).
		AssertProp("auth.impersonating", true)

	client.Get("/admin/users").AssertForbidden()

	client.Delete("/impersonation").
		AssertRedirect("/admin/users").
		AssertAuthenticatedAs(&admin).
		AssertProp("auth.impersonating", false)
}

func TestLoggingOutWhileImpersonatingReturnsToTheAdministrator(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))
	player := client.Create(factories.User)
	logIn(client, &admin)
	client.Post(client.Route("admin.users.impersonation.store", &player), nil).AssertAuthenticatedAs(&player)

	client.Post("/logout", nil).
		AssertRedirect("/admin/users").
		AssertAuthenticatedAs(&admin).
		AssertProp("auth.impersonating", false)

	client.Post("/logout", nil).AssertRedirect("/login").AssertGuest()
}

func TestOnlyAdministratorsCanImpersonateNonAdministrators(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))
	otherAdmin := client.Create(factories.User.State(factories.Admin))
	player := client.Create(factories.User)
	otherPlayer := client.Create(factories.User)

	logIn(client, &admin)
	client.Post(client.Route("admin.users.impersonation.store", &otherAdmin), nil).AssertForbidden()
	client.Get("/dashboard").AssertProp("auth.user.email", admin.Email)

	guest := client.NewBrowser()
	logIn(guest, &player)
	guest.Get("/admin/users").AssertForbidden()
	guest.Post(guest.Route("admin.users.impersonation.store", &otherPlayer), nil).AssertForbidden()
	guest.Get("/dashboard").AssertProp("auth.user.email", player.Email)
}

func TestAdminUsersPageListsAccounts(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin, func(_ *factory.Faker, u *models.User) { u.Name = "Alice" }))
	client.Create(factories.User.State(func(_ *factory.Faker, u *models.User) { u.Name = "Bob" }))

	client.ActingAs(&admin).Get("/admin/users").
		AssertInertia("Admin/Users/Index").
		AssertProp("users.0.name", "Alice").
		AssertProp("users.1.name", "Bob")
}

func logIn(client *laraveltest.Client, user *models.User) {
	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).AssertAuthenticatedAs(user)
}
