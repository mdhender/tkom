package feature_test

import (
	"context"
	"net/url"
	"testing"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestAdminCanChangeAnotherAccountsRole(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))
	player := client.Create(factories.User)
	otherAdmin := client.Create(factories.User.State(factories.Admin))

	client.ActingAs(&admin).
		Patch(client.Route("admin.users.role.update", &player), url.Values{"role": {"administrator"}}).
		AssertRedirect("/admin/users")
	assertAdmin(t, client.Context(), player.ID, true)

	client.ActingAs(&admin).
		Patch(client.Route("admin.users.role.update", &otherAdmin), url.Values{"role": {"member"}}).
		AssertRedirect("/admin/users")
	assertAdmin(t, client.Context(), otherAdmin.ID, false)

	client.ActingAs(&admin).
		Patch(client.Route("admin.users.role.update", &player), url.Values{"role": {"owner"}}).
		AssertInvalid("role")
	assertAdmin(t, client.Context(), player.ID, true)
}

func TestAdminCannotChangeTheirOwnRoleAndMembersCannotChangeRoles(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))
	player := client.Create(factories.User)
	otherPlayer := client.Create(factories.User)

	client.ActingAs(&admin).
		Patch(client.Route("admin.users.role.update", &admin), url.Values{"role": {"member"}}).
		AssertForbidden()
	assertAdmin(t, client.Context(), admin.ID, true)

	client.ActingAs(&player).
		Patch(client.Route("admin.users.role.update", &otherPlayer), url.Values{"role": {"administrator"}}).
		AssertForbidden()
	client.ActingAs(&player).
		Patch(client.Route("admin.users.role.update", &player), url.Values{"role": {"administrator"}}).
		AssertForbidden()
	assertAdmin(t, client.Context(), otherPlayer.ID, false)
	assertAdmin(t, client.Context(), player.ID, false)
}

func assertAdmin(t *testing.T, ctx context.Context, id int64, want bool) {
	t.Helper()

	user, err := model.Find[models.User](ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if user.IsAdmin != want {
		t.Fatalf("user %d IsAdmin = %v, want %v", id, user.IsAdmin, want)
	}
}
