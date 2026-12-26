package feature_test

import (
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func createGame(t *testing.T, client *laraveltest.Client, admin *models.User, name string) models.Game {
	t.Helper()

	client.ActingAs(admin).Post("/games", url.Values{"name": {name}}).AssertRedirectContains("/games/")

	game, err := model.Query[models.Game]().WhereEq("name", name).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return game
}

func accountForm(user models.User) url.Values {
	return url.Values{"user_id": {strconv.FormatInt(user.ID, 10)}}
}

func position(t *testing.T, client *laraveltest.Client, game models.Game, user models.User) models.GamePlayer {
	t.Helper()

	p, err := model.Query[models.GamePlayer]().
		WhereEq("game_id", game.ID).
		WhereEq("user_id", user.ID).
		First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return p
}

func TestNewGameMap(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))
	game := createGame(t, client, &admin, "Medokh I")
	hexes, err := model.Query[models.Hex]().WhereEq("game_id", game.ID).
		OrderBy("y").OrderBy("x").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(hexes) != 10_000 {
		t.Fatalf("got %d hexes, want 10,000", len(hexes))
	}
	// Region rows run north to south, as in notes/tribal-setup.md.
	regions := []string{
		"....F.M...",
		".H.W.T....",
		"F.M.H.W.T.",
		"...F.M.H.W",
		"T.....F.M.",
		".H.W...T..",
		"F.M.H.W.T.",
		"...F.M.H.W",
		"..T...F.M.",
		"...H.W.T..",
	}
	terrain := map[byte]models.Terrain{
		'.': models.Plains, 'F': models.Forests, 'M': models.Mountains,
		'H': models.Hills, 'W': models.Wastelands, 'T': models.ForestedHills,
	}
	for i, h := range hexes {
		x, y := i%100, i/100
		want := terrain[regions[9-y/10][x/10]]
		if h.X != x || h.Y != y || h.Terrain != want || h.Frozen || h.Desert || h.Volcanic {
			t.Fatalf("expected %s at (%d,%d) with all flags off, got %+v", want, x, y, h)
		}
	}

	h := &hexes[137]
	h.Terrain, h.Frozen, h.Volcanic = models.Badlands, true, true
	if err := model.Save(client.Context(), h); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("hexes", db.Values{
		"game_id": game.ID, "x": 37, "y": 1, "terrain": "wastelands",
		"frozen": true, "desert": false, "volcanic": true,
	})
}

func TestOnlyAdministratorsCreateAndDeleteGames(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))
	gm := client.Create(factories.User)
	game := createGame(t, client, &admin, "Medokh I")
	client.ActingAs(&admin).Post(client.Route("games.masters.store", &game), accountForm(gm))

	client.ActingAs(&gm).Get("/games/create").AssertForbidden()
	client.ActingAs(&gm).Post("/games", url.Values{"name": {"Rogue Game"}}).AssertForbidden()
	client.ActingAs(&gm).Delete(client.Route("games.destroy", &game)).AssertForbidden()
	client.AssertDatabaseMissing("games", db.Values{"name": "Rogue Game"})

	client.ActingAs(&admin).Post("/games", url.Values{"name": {"Medokh I"}}).AssertInvalid("name")

	client.ActingAs(&admin).Delete(client.Route("games.destroy", &game)).AssertRedirect("/games")
	client.AssertModelMissing(&game)
	client.AssertDatabaseMissing("hexes", db.Values{"game_id": game.ID})
}

func TestAccountsHoldOnlyOnePositionPerGame(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))
	player := client.Create(factories.User)
	first := createGame(t, client, &admin, "Medokh I")
	second := createGame(t, client, &admin, "Medokh II")

	client.ActingAs(&admin).Post(client.Route("games.players.store", &first), accountForm(player)).
		AssertRedirectToRoute("games.show", &first)
	client.ActingAs(&admin).Post(client.Route("games.players.store", &first), accountForm(player)).
		AssertInvalidMessage("user_id", "already has a position")
	client.ActingAs(&admin).Post(client.Route("games.players.store", &second), accountForm(player)).
		AssertRedirectToRoute("games.show", &second)
	client.ActingAs(&admin).Post(client.Route("games.players.store", &first), url.Values{"user_id": {"-1"}}).
		AssertInvalid("user_id")

	client.ActingAs(&admin).Post(client.Route("games.players.store", &first), accountForm(admin)).
		AssertRedirectToRoute("games.show", &first)

	count, err := model.Query[models.GamePlayer]().WhereEq("game_id", first.ID).Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if count != 2 {
		t.Fatalf("positions in first game = %d, want 2", count)
	}
}

func TestGameStartRequiresTribesForActivePlayersInThisGame(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))
	player := client.Create(factories.User)
	game := createGame(t, client, &admin, "Medokh I")
	other := createGame(t, client, &admin, "Medokh II")
	base := client.Route("games.show", &game)
	client.ActingAs(&admin).Post(base+"/players", accountForm(admin))
	client.ActingAs(&admin).Post(base+"/players", accountForm(player))
	client.ActingAs(&admin).Post(client.Route("games.players.store", &other), accountForm(player))
	ready := client.Route("games.players.update", "game", &game, "player", position(t, client, game, admin).ID)
	waiting := client.Route("games.players.update", "game", &game, "player", position(t, client, game, player).ID)
	client.ActingAs(&admin).Post(ready+"/tribe", url.Values{"tribe_id": {"33"}, "confirmed": {"true"}}).AssertRedirect(base)

	client.ActingAs(&admin).Post(base+"/start", nil).AssertInvalid("start")
	client.AssertDatabaseHas("games", db.Values{"id": game.ID, "started_at": nil})
	client.ActingAs(&admin).Patch(waiting, url.Values{"status": {"inactive"}}).AssertRedirect(base)
	client.ActingAs(&admin).Post(base+"/start", nil).AssertRedirect(base)
	client.Refresh(&game)
	if game.StartedAt == nil {
		t.Fatal("inactive players and players in other games should not block start")
	}
}

func TestStartingPosition(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))
	user := client.Create(factories.User)
	game := createGame(t, client, &admin, "The Great Plains")
	base := client.Route("games.show", &game)
	client.ActingAs(&admin).Post(base+"/players", accountForm(user))
	player := position(t, client, game, user)
	path := client.Route("games.players.update", "game", &game, "player", player.ID)
	client.ActingAs(&user).Post(path+"/tribe", url.Values{"tribe_id": {"1"}, "confirmed": {"true"}}).AssertRedirect(base)
	despot := url.Values{"government": {"Despot"}}
	client.ActingAs(&user).Patch(base+"/government", despot).AssertForbidden()
	client.ActingAs(&user).Post(base+"/towns", nil).AssertForbidden()
	client.ActingAs(&admin).Post(base+"/start", nil).AssertRedirect(base)
	client.ActingAs(&admin).Get(base).AssertPropMissing("assets")
	client.ActingAs(&admin).Patch(base+"/government", despot).AssertNotFound()
	client.ActingAs(&admin).Post(base+"/towns", nil).AssertNotFound()

	client.ActingAs(&user).Get(base).AssertProp("assets.government", "Monarchy").
		AssertPropCount("assets.sites", 37).AssertPropCount("assets.settlements", 3).
		AssertProp("assets.settlements.2.site.x", 24).AssertProp("assets.settlements.2.site.y", 94).
		AssertProp("assets.settlements.2.castle", true).
		AssertProp("assets.settlements.2.armies.2.soldiers", 500)
	hex := func(g models.Game, x, y int) string {
		t.Helper()
		h, err := model.Query[models.Hex]().WhereEq("game_id", g.ID).WhereEq("x", x).WhereEq("y", y).First(client.Context())
		if err != nil {
			t.Fatal(err)
		}
		return strconv.FormatInt(h.ID, 10)
	}
	other := createGame(t, client, &admin, "Other campaign")
	first, second := hex(game, 24, 97), hex(game, 26, 94)
	for _, invalid := range []string{hex(game, 27, 97), hex(other, 26, 94)} {
		client.ActingAs(&user).Post(base+"/towns", url.Values{"first": {first}, "second": {invalid}}).AssertInvalid("second")
	}
	client.ActingAs(&user).Post(base+"/towns", url.Values{"first": {first}, "second": {second}}).AssertRedirect(base)
	client.ActingAs(&user).Post(base+"/towns", url.Values{"first": {second}, "second": {first}}).AssertInvalid("first")
	client.ActingAs(&user).Patch(base+"/government", url.Values{"government": {"Monarchy"}}).AssertInvalid("government")
	client.ActingAs(&user).Patch(base+"/government", despot).AssertRedirect(base)
	client.ActingAs(&user).Patch(base+"/government", url.Values{"government": {"Republican"}}).AssertInvalid("government")
	client.ActingAs(&user).Get(base).AssertProp("assets.government", "Despot").AssertPropCount("assets.sites", 0).
		AssertProp("assets.settlements.0.site.y", 97).AssertProp("assets.settlements.1.site.x", 26)
	client.ActingAs(&admin).Delete(base).AssertRedirectToRoute("games.index")
}

func TestTribeClaimsAndPregameRemovals(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))
	gm := client.Create(factories.User)
	first := client.Create(factories.User)
	second := client.Create(factories.User)
	game := createGame(t, client, &admin, "Medokh I")
	other := createGame(t, client, &admin, "Medokh II")
	base := client.Route("games.show", &game)
	client.ActingAs(&admin).Post(base+"/masters", accountForm(gm))
	client.ActingAs(&gm).Post(base+"/players", accountForm(first))
	client.ActingAs(&gm).Post(base+"/players", accountForm(second))
	client.ActingAs(&admin).Post(client.Route("games.players.store", &other), accountForm(second))
	playerURL := func(g models.Game, u models.User) string {
		return client.Route("games.players.update", "game", &g, "player", position(t, client, g, u).ID)
	}
	a, b, c := playerURL(game, first), playerURL(game, second), playerURL(other, second)
	pick := url.Values{"tribe_id": {"33"}, "confirmed": {"true"}}

	client.ActingAs(&first).Get(base).
		AssertPropCount("players", 1).
		AssertPropCount("availableTribes", 42).
		AssertProp("availableTribes.0.race", "Dwarves").
		AssertProp("availableTribes.0.name", "Clan Bloodstone").
		AssertProp("availableTribes.0.region", "High Rock Mountains").
		AssertPropMissing("tribes")
	client.ActingAs(&first).Post(b+"/tribe", pick).AssertNotFound()
	client.ActingAs(&first).Post(a+"/tribe", url.Values{"tribe_id": {"33"}}).AssertInvalid("confirmed")
	client.ActingAs(&first).Post(a+"/tribe", url.Values{"tribe_id": {"43"}, "confirmed": {"true"}}).AssertInvalid("tribe_id")
	client.ActingAs(&first).Post(a+"/tribe", pick).AssertRedirect(base).
		AssertPropCount("players", 2).AssertProp("myTribe.id", 33).AssertPropMissing("availableTribes")
	client.ActingAs(&first).Post(a+"/tribe", url.Values{"tribe_id": {"15"}, "confirmed": {"true"}}).AssertInvalid("tribe_id")

	client.ActingAs(&second).Get(base).AssertPropCount("availableTribes", 41).
		AssertProp("availableTribes.0.name", "Clan Borimor").AssertPropMissing("players.0.tribe_id")
	client.ActingAs(&second).Post(b+"/tribe", pick).AssertInvalid("tribe_id")
	client.ActingAs(&second).Post(c+"/tribe", pick).AssertRedirectToRoute("games.show", &other)

	client.ActingAs(&gm).Get(base).AssertPropCount("tribes", 42).
		AssertProp("players.0.tribe_id", 33).AssertProp("players.0.name", first.Name)
	client.ActingAs(&first).Delete(a + "/tribe").AssertForbidden()
	client.ActingAs(&first).Delete(b).AssertForbidden()
	client.ActingAs(&first).Post(base+"/start", nil).AssertForbidden()
	client.ActingAs(&gm).Delete(a + "/tribe").AssertRedirect(base)
	client.ActingAs(&first).Get(base).AssertPropCount("availableTribes", 42)
	client.ActingAs(&second).Post(b+"/tribe", pick).AssertRedirect(base)
	client.ActingAs(&gm).Delete(b).AssertRedirect(base)
	client.ActingAs(&second).Get(base).AssertNotFound()

	client.ActingAs(&first).Post(a+"/tribe", pick).AssertRedirect(base)
	client.ActingAs(&gm).Post(base+"/start", nil).AssertRedirect(base)
	client.ActingAs(&gm).Delete(a + "/tribe").AssertForbidden()
	client.ActingAs(&gm).Delete(a).AssertForbidden()
	client.ActingAs(&first).Get(base).AssertProp("myTribe.id", 33)
}

func TestGameMastersManageOnlyTheirOwnGames(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))
	gm := client.Create(factories.User)
	player := client.Create(factories.User)
	mine := createGame(t, client, &admin, "Medokh I")
	other := createGame(t, client, &admin, "Medokh II")

	client.ActingAs(&admin).Post(client.Route("games.masters.store", &mine), accountForm(gm)).
		AssertRedirectToRoute("games.show", &mine)

	client.ActingAs(&gm).Post(client.Route("games.players.store", &mine), accountForm(player)).
		AssertRedirectToRoute("games.show", &mine)
	client.ActingAs(&gm).Post(client.Route("games.players.store", &mine), accountForm(gm)).
		AssertRedirectToRoute("games.show", &mine)
	client.ActingAs(&gm).Get(client.Route("games.show", &mine)).
		AssertPropCount("availablePlayers", 1).
		AssertProp("availablePlayers.0.name", admin.Name).
		AssertPropMissing("availablePlayers.0.email").
		AssertPropMissing("availableMasters")
	client.ActingAs(&admin).Get(client.Route("games.show", &mine)).
		AssertPropCount("availableMasters", 1).
		AssertProp("availableMasters.0.id", player.ID)
	client.ActingAs(&gm).Patch(client.Route("games.show", &mine), url.Values{"name": {"Medokh Prime"}}).
		AssertRedirectToRoute("games.show", &mine)
	client.AssertDatabaseHas("games", db.Values{"id": mine.ID, "name": "Medokh Prime"})

	client.ActingAs(&gm).Get(client.Route("games.show", &other)).AssertNotFound()
	client.ActingAs(&gm).Get(client.Route("games.edit", &other)).AssertNotFound()
	client.ActingAs(&gm).Post(client.Route("games.players.store", &other), accountForm(player)).
		AssertNotFound()

	client.ActingAs(&gm).Post(client.Route("games.masters.store", &mine), accountForm(player)).
		AssertForbidden()
	client.ActingAs(&player).Get(client.Route("games.edit", &mine)).AssertForbidden()
}

func TestQuittingPlayersAreMarkedInactiveNotRemoved(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))
	gm := client.Create(factories.User)
	player := client.Create(factories.User)
	game := createGame(t, client, &admin, "Medokh I")
	other := createGame(t, client, &admin, "Medokh II")
	client.ActingAs(&admin).Post(client.Route("games.masters.store", &game), accountForm(gm))
	client.ActingAs(&admin).Post(client.Route("games.players.store", &game), accountForm(player))
	client.ActingAs(&admin).Post(client.Route("games.players.store", &other), accountForm(player))
	pos := position(t, client, game, player)
	otherPos := position(t, client, other, player)

	client.ActingAs(&player).
		Patch(client.Route("games.players.update", "game", &game, "player", pos.ID), url.Values{"status": {"inactive"}}).
		AssertForbidden()

	client.ActingAs(&gm).
		Patch(client.Route("games.players.update", "game", &game, "player", pos.ID), url.Values{"status": {"inactive"}}).
		AssertRedirectToRoute("games.show", &game).
		AssertProp("players.0.status", "inactive")
	client.AssertDatabaseHas("game_players", db.Values{"id": pos.ID, "status": "inactive"})

	client.ActingAs(&gm).
		Patch(client.Route("games.players.update", "game", &game, "player", otherPos.ID), url.Values{"status": {"inactive"}}).
		AssertNotFound()
	client.AssertDatabaseHas("game_players", db.Values{"id": otherPos.ID, "status": "active"})

	client.ActingAs(&admin).
		Patch(client.Route("games.players.update", "game", &game, "player", pos.ID), url.Values{"status": {"active"}}).
		AssertRedirectToRoute("games.show", &game)
	client.AssertDatabaseHas("game_players", db.Values{"id": pos.ID, "status": "active"})

	client.ActingAs(&player).Get(client.Route("games.show", &game)).
		AssertOK().
		AssertProp("players.0.name", player.Name).
		AssertPropMissing("players.0.email").
		AssertPropMissing("availablePlayers").
		AssertPropMissing("availableMasters").
		AssertProp("can.manage", false)
}

func TestAdministratorsAssignAndRemoveGameMasters(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))
	otherAdmin := client.Create(factories.User.State(factories.Admin))
	gm := client.Create(factories.User)
	game := createGame(t, client, &admin, "Medokh I")

	client.ActingAs(&admin).Post(client.Route("games.masters.store", &game), accountForm(otherAdmin)).
		AssertInvalid("user_id")
	client.ActingAs(&admin).Post(client.Route("games.masters.store", &game), accountForm(gm))
	client.ActingAs(&admin).Post(client.Route("games.masters.store", &game), accountForm(gm)).
		AssertInvalidMessage("user_id", "already a game master")

	master, err := model.Query[models.GameMaster]().WhereEq("user_id", gm.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&gm).Delete(client.Route("games.masters.destroy", "game", &game, "master", master.ID)).AssertForbidden()
	client.ActingAs(&admin).Delete(client.Route("games.masters.destroy", "game", &game, "master", master.ID)).
		AssertRedirectToRoute("games.show", &game)
	client.AssertModelMissing(&master)
	client.ActingAs(&gm).Get(client.Route("games.show", &game)).AssertNotFound()
}

func TestGamesListShowsOnlyGamesTheAccountBelongsTo(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))
	player := client.Create(factories.User)
	createGame(t, client, &admin, "Alpha")
	beta := createGame(t, client, &admin, "Beta")
	client.ActingAs(&admin).Post(client.Route("games.players.store", &beta), accountForm(player))

	client.ActingAs(&admin).Get("/games").AssertPropCount("games", 2)
	client.ActingAs(&player).Get("/games").
		AssertPropCount("games", 1).
		AssertProp("games.0.name", "Beta").
		AssertProp("games.0.player_status", "active").
		AssertProp("games.0.is_master", false).
		AssertProp("games.0.active_players_count", 1)
}
