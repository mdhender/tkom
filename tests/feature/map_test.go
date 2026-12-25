package feature_test

import (
	"testing"

	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestMapKnowledge(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	admin := client.Create(factories.User.State(factories.Admin))
	game := createGame(t, client, &admin, "Medokh")
	mapURL := client.Route("games.map.show", &game)
	client.ActingAs(&admin).Get(mapURL).AssertOK().AssertInertia("Games/Map").
		AssertProp("game.id", game.ID).
		AssertPropCount("hexes", 10_000).
		AssertProp("hexes.9940.x", 40).
		AssertProp("hexes.9940.y", 99).
		AssertProp("hexes.9940.terrain", "forests")
	user := client.Create(factories.User)
	other := client.Create(factories.User)
	windriders, highElves := 1, 2
	player := models.GamePlayer{GameID: game.ID, UserID: user.ID, TribeID: &windriders}
	adminPlayer := models.GamePlayer{GameID: game.ID, UserID: admin.ID, TribeID: &highElves}
	for _, p := range []*models.GamePlayer{&player, &adminPlayer} {
		if err := model.Create(ctx, p); err != nil {
			t.Fatal(err)
		}
	}
	client.ActingAs(&admin).Get(mapURL).AssertOK().
		AssertPropCount("tribes", 2).
		AssertProp("tribes.0.name", "High Elves of the North").
		AssertProp("tribes.0.player", admin.Name).
		AssertProp("tribes.0.x", 44).
		AssertProp("tribes.1.name", "Windriders of the Great Plains").
		AssertProp("tribes.1.player", user.Name).
		AssertProp("tribes.1.y", 94)
	hex, err := model.Query[models.Hex]().WhereEq("game_id", game.ID).WhereEq("x", 5).WhereEq("y", 7).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	client.Create(factories.PlayerHex.For(adminPlayer).For(hex))
	if m, err := actions.MapHexes(ctx, game.ID, &user); err != nil || len(m) != 0 {
		t.Fatalf("new player sees %d hexes: %v", len(m), err)
	}
	if _, err := actions.MapHexes(ctx, game.ID, &other); err == nil {
		t.Fatal("outsider could read map")
	}

	old := hex
	old.Terrain, old.Frozen, old.Volcanic = models.Hills, true, true
	hex.Terrain, hex.Desert = models.Wastelands, true
	if err := model.Save(ctx, &hex); err != nil {
		t.Fatal(err)
	}
	if err := actions.ObserveHexes(ctx, player.ID, 3, old); err != nil {
		t.Fatal(err)
	}
	check := func(turn int, want models.Hex) {
		t.Helper()
		m, err := actions.MapHexes(ctx, game.ID, &user)
		if err != nil || len(m) != 1 {
			t.Fatalf("expected one observed hex, got %d: %v", len(m), err)
		}
		h := m[0]
		if h.X != 5 || h.Y != 7 || h.LastSeenTurn == nil || *h.LastSeenTurn != turn ||
			h.Terrain != want.Terrain || h.Frozen != want.Frozen || h.Desert != want.Desert || h.Volcanic != want.Volcanic {
			t.Fatalf("expected turn %d snapshot of %+v, got %+v", turn, want, h)
		}
	}
	check(3, old)
	if err := actions.ObserveHexes(ctx, player.ID, 5, models.Hex{ID: hex.ID}); err == nil {
		t.Error("accepted an observation without terrain")
	}
	check(3, old)
	if err := model.Create(ctx, &models.GameMaster{GameID: game.ID, UserID: other.ID}); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&user).Get(mapURL).AssertForbidden()
	client.ActingAs(&other).Get(mapURL).AssertForbidden()
	for _, viewer := range []*models.User{&admin, &other} {
		world, err := actions.MapHexes(ctx, game.ID, viewer)
		if err != nil || len(world) != 10_000 {
			t.Fatalf("expected world map, got %d hexes: %v", len(world), err)
		}
		if h := world[705]; h.Terrain != models.Wastelands || !h.Desert || h.LastSeenTurn != nil {
			t.Fatalf("expected actual world state, got %+v", h)
		}
	}
	if err := actions.ObserveHexes(ctx, player.ID, 5, hex); err != nil {
		t.Fatal(err)
	}
	if err := actions.ObserveHexes(ctx, player.ID, 3, old); err != nil {
		t.Fatal(err)
	}
	check(5, hex)
	hex.Desert = false
	if err := actions.ObserveHexes(ctx, player.ID, 5, hex); err != nil {
		t.Fatal(err)
	}
	check(5, hex)
}

func TestPlayersRememberDifferentSnapshots(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	admin := client.Create(factories.User.State(factories.Admin))
	game := createGame(t, client, &admin, "Medokh")
	first, second := client.Create(factories.User), client.Create(factories.User)
	a := models.GamePlayer{GameID: game.ID, UserID: first.ID}
	b := models.GamePlayer{GameID: game.ID, UserID: second.ID}
	for _, p := range []*models.GamePlayer{&a, &b} {
		if err := model.Create(ctx, p); err != nil {
			t.Fatal(err)
		}
	}
	hexes, err := model.Query[models.Hex]().WhereEq("game_id", game.ID).OrderBy("y").OrderBy("x").Limit(2).Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	hexes[1].Terrain = models.Forests
	if err := actions.ObserveHexes(ctx, a.ID, 3, hexes...); err != nil {
		t.Fatal(err)
	}
	h := hexes[0]
	h.Terrain = models.Hills
	if err := actions.ObserveHexes(ctx, b.ID, 4, h); err != nil {
		t.Fatal(err)
	}
	h.Terrain = "Badlands"
	if err := actions.ObserveHexes(ctx, a.ID, 5, h); err != nil {
		t.Fatal(err)
	}
	m, err := actions.MapHexes(ctx, game.ID, &first)
	if err != nil || len(m) != 2 || m[0].Terrain != models.Wastelands || m[1].Terrain != models.Forests ||
		m[1].LastSeenTurn == nil || *m[1].LastSeenTurn != 3 {
		t.Errorf("first player should remember wastelands and the original forest, got %+v: %v", m, err)
	}
	m, err = actions.MapHexes(ctx, game.ID, &second)
	if err != nil || len(m) != 1 || m[0].Terrain != models.Hills || m[0].LastSeenTurn == nil || *m[0].LastSeenTurn != 4 {
		t.Errorf("second player should remember only the hills, got %+v: %v", m, err)
	}
}

func TestObservationBatchValidation(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	admin := client.Create(factories.User.State(factories.Admin))
	game := createGame(t, client, &admin, "First")
	other := createGame(t, client, &admin, "Second")
	player := models.GamePlayer{GameID: game.ID, UserID: admin.ID}
	if err := model.Create(ctx, &player); err != nil {
		t.Fatal(err)
	}
	hexes, err := model.Query[models.Hex]().WhereEq("game_id", game.ID).Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	foreign, err := model.Query[models.Hex]().WhereEq("game_id", other.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := actions.ObserveHexes(ctx, player.ID, 2, hexes[0], foreign); err == nil {
		t.Fatal("accepted observation from another game")
	}
	if err := actions.ObserveHexes(ctx, player.ID, -1, hexes[0]); err == nil {
		t.Fatal("accepted a negative observation turn")
	}
	if err := actions.ObserveHexes(ctx, player.ID, 2, hexes[0], hexes[0]); err == nil {
		t.Fatal("accepted a duplicate hex")
	}
	last := &hexes[len(hexes)-1]
	last.Terrain = "desert"
	if err := actions.ObserveHexes(ctx, player.ID, 2, hexes...); err == nil {
		t.Fatal("accepted invalid terrain in a mixed batch")
	}
	client.AssertDatabaseEmpty("player_hexes")
	last.Terrain = models.Plains
	if err := actions.ObserveHexes(ctx, player.ID, 2, hexes...); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseCount("player_hexes", 10_000)
	if err := model.Delete(ctx, &game); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseEmpty("player_hexes")
}
