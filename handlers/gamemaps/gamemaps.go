package gamemaps

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.AdministerGames()); err != nil {
		return web.Fail(err)
	}

	game, err := model.FromRoute[models.Game](r)
	if err != nil {
		return web.Fail(err)
	}

	hexes, err := actions.MapHexes(r, game.ID, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}

	tribes, err := actions.TribeLocations(r, game.ID)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Games/Map", inertia.Props{
		"game":   game,
		"hexes":  hexes,
		"tribes": tribes,
		"width":  models.MapWidth,
		"height": models.MapHeight,
	})
}
