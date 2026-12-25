package gameplayers

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type NewPlayer struct {
	UserID int64 `json:"user_id"`
}

func (f *NewPlayer) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.UserID, rule.Required, model.Exists[models.User]()),
	)
}

type StatusChange struct {
	Status models.PlayerStatus `json:"status"`
}

func (f *StatusChange) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Status, rule.Required, rule.In(models.PlayerActive, models.PlayerInactive)),
	)
}

func Store(r *web.Request) *web.Response {
	game, err := model.FromRoute[models.Game](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ManageGame(&game)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[NewPlayer]()
	if err != nil {
		return web.Fail(err)
	}

	user, err := model.Find[models.User](r, form.UserID)
	if err != nil {
		return web.Fail(err)
	}

	player := models.GamePlayer{GameID: game.ID, UserID: user.ID}
	if err := model.Create(r, &player); err != nil {
		if db.IsUniqueViolation(err) {
			return web.Invalid("user_id", "This account already has a position in this game.")
		}

		return web.Fail(err)
	}

	inertia.Flash(r, "toast", user.Name+" joined the game.")

	return web.RedirectRoute("games.show", &game)
}

func Update(r *web.Request) *web.Response {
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

	form, err := r.Validate[StatusChange]()
	if err != nil {
		return web.Fail(err)
	}

	player.Status = form.Status
	if err := model.Save(r, &player); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Player status updated.")

	return web.RedirectRoute("games.show", &game)
}
