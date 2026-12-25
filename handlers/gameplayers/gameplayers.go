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
	Email string `json:"email" transform:"lowercase"`
}

func (f *NewPlayer) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email, model.Exists[models.User]("email")),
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

	user, err := model.Query[models.User]().WhereEq("email", form.Email).First(r)
	if err != nil {
		return web.Fail(err)
	}

	player := models.GamePlayer{GameID: game.ID, UserID: user.ID}
	if err := model.Create(r, &player); err != nil {
		if db.IsUniqueViolation(err) {
			return web.Invalid("email", "This account already has a position in this game.")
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
