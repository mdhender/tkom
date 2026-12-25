package gamestarts

import (
	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Store(r *web.Request) *web.Response {
	game, err := model.FromRoute[models.Game](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ManageGame(&game)); err != nil {
		return web.Fail(err)
	}
	if game.StartedAt != nil {
		return web.RedirectRoute("games.show", &game)
	}

	waiting := db.Table("game_players").WhereEq("game_id", game.ID).
		WhereEq("status", models.PlayerActive).WhereNull("tribe_id")
	now := date.Now(r)
	started, err := db.Table("games").WhereEq("id", game.ID).WhereNull("started_at").
		WhereNotExists(waiting).Update(r, db.Values{"started_at": now, "updated_at": now})
	if err != nil {
		return web.Fail(err)
	}
	if started == 0 {
		return web.Invalid("start", "Every active player must choose a tribe before the game can start.")
	}
	return web.RedirectRoute("games.show", &game)
}
