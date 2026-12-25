package feature_test

import (
	"net/url"
	"testing"
	"time"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestAdministratorsSeeAnOverviewOnTheDashboard(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))
	oldPlayer := client.Create(factories.User)
	game := createGame(t, client, &admin, "Medokh I")
	client.ActingAs(&admin).Post(client.Route("games.players.store", &game), url.Values{"email": {oldPlayer.Email}})
	client.ActingAs(&admin).Post(client.Route("games.players.store", &game), url.Values{"email": {admin.Email}})
	pos := position(t, client, game, admin)
	client.ActingAs(&admin).Patch(client.Route("games.players.update", "game", &game, "player", pos.ID), url.Values{"status": {"inactive"}})

	client.Travel(8 * 24 * time.Hour)
	client.Create(factories.User.State(factories.Admin))
	newPlayer := client.Create(factories.User)
	inviteLink(t, client, &admin, "soon@example.com")

	client.Travel(6 * 24 * time.Hour)
	inviteLink(t, client, &admin, "fresh@example.com")
	inviteLink(t, client, &admin, "gone@example.com")
	gone, err := model.Query[models.Invitation]().WhereEq("email", "gone@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&admin).Post(client.Route("admin.invitations.expiration.store", &gone), nil)

	client.ActingAs(&admin).Get("/dashboard").
		AssertOK().
		AssertInertia("Dashboard").
		AssertProp("overview.accounts", 4).
		AssertProp("overview.joined_this_week", 2).
		AssertProp("overview.games", 1).
		AssertProp("overview.active_players", 1).
		AssertProp("overview.pending_invitations", 2).
		AssertProp("overview.expiring_soon", 1).
		AssertProp("overview.recent_users.0.email", newPlayer.Email)
}

func TestPlayersSeeTheirGamesButNotTheAdministratorOverview(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))
	player := client.Create(factories.User)
	createGame(t, client, &admin, "Alpha")
	beta := createGame(t, client, &admin, "Beta")
	client.ActingAs(&admin).Post(client.Route("games.players.store", &beta), url.Values{"email": {player.Email}})

	client.ActingAs(&player).Get("/dashboard").
		AssertOK().
		AssertInertia("Dashboard").
		AssertPropMissing("overview").
		AssertPropCount("games", 1).
		AssertProp("games.0.name", "Beta")
}
