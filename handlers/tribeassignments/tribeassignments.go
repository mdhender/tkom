package tribeassignments

import (
	"net/http"
	"slices"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Choice struct {
	TribeID   int  `json:"tribe_id"`
	Confirmed bool `json:"confirmed"`
}

func (f *Choice) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.TribeID, rule.Required), rule.Field(&f.Confirmed, rule.Accepted))
}

func Store(r *web.Request) *web.Response {
	game, err := model.FromRoute[models.Game](r)
	if err != nil {
		return web.Fail(err)
	}
	player, err := model.FromRoute[models.GamePlayer](r, "player")
	if err != nil {
		return web.Fail(err)
	}
	if player.GameID != game.ID || player.UserID != models.CurrentUser(r).ID {
		return web.Abort(http.StatusNotFound)
	}
	if player.Status != models.PlayerActive {
		return web.Abort(http.StatusForbidden)
	}
	form, err := r.Validate[Choice]()
	if err != nil {
		return web.Fail(err)
	}
	tribes, err := actions.Tribes()
	if err != nil {
		return web.Fail(err)
	}
	if !slices.ContainsFunc(tribes, func(t actions.Tribe) bool { return t.ID == form.TribeID }) {
		return web.Invalid("tribe_id", "Choose a playable tribe.")
	}
	n, err := db.Table("game_players").WhereEq("id", player.ID).WhereEq("status", models.PlayerActive).WhereNull("tribe_id").
		Update(r, db.Values{"tribe_id": form.TribeID, "updated_at": date.Now(r)})
	if err != nil {
		if db.IsUniqueViolation(err) {
			return web.Invalid("tribe_id", "Another player claimed that tribe. Choose another.")
		}
		return web.Fail(err)
	}
	if n == 0 {
		return web.Invalid("tribe_id", "You can only choose once per game.")
	}
	return web.RedirectRoute("games.show", &game)
}

func Destroy(r *web.Request) *web.Response {
	game, err := model.FromRoute[models.Game](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ManageGame(&game)); err != nil {
		return web.Fail(err)
	}
	player, err := model.FromRoute[models.GamePlayer](r, "player")
	if err != nil {
		return web.Fail(err)
	}
	if player.GameID != game.ID {
		return web.Abort(http.StatusNotFound)
	}
	n, err := player.BeforeStart().Update(r, db.Values{"tribe_id": nil, "updated_at": date.Now(r)})
	if err != nil {
		return web.Fail(err)
	}
	if n == 0 {
		return web.Abort(http.StatusForbidden)
	}
	return web.RedirectRoute("games.show", &game)
}
