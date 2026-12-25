package gamemasters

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

type NewMaster struct {
	Email string `json:"email" transform:"lowercase"`
}

func (NewMaster) Authorize(r *web.Request) error {
	return auth.Authorize(r, models.AdministerGames())
}

func (f *NewMaster) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email, model.Exists[models.User]("email")),
	)
}

func Store(r *web.Request) *web.Response {
	game, err := model.FromRoute[models.Game](r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[NewMaster]()
	if err != nil {
		return web.Fail(err)
	}

	user, err := model.Query[models.User]().WhereEq("email", form.Email).First(r)
	if err != nil {
		return web.Fail(err)
	}
	if user.IsAdmin {
		return web.Invalid("email", "Administrators already manage every game.")
	}

	master := models.GameMaster{GameID: game.ID, UserID: user.ID}
	if err := model.Create(r, &master); err != nil {
		if db.IsUniqueViolation(err) {
			return web.Invalid("email", "This account is already a game master of this game.")
		}

		return web.Fail(err)
	}

	inertia.Flash(r, "toast", user.Name+" is now a game master.")

	return web.RedirectRoute("games.show", &game)
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.AdministerGames()); err != nil {
		return web.Fail(err)
	}

	game, err := model.FromRoute[models.Game](r)
	if err != nil {
		return web.Fail(err)
	}

	master, err := model.FromRoute[models.GameMaster](r, "master")
	if err != nil {
		return web.Fail(err)
	}
	if master.GameID != game.ID {
		return web.Abort(http.StatusNotFound)
	}

	if err := model.Delete(r, &master); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Game master removed.")

	return web.RedirectRoute("games.show", &game)
}
