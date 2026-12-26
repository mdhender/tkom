package startingpositions

import (
	"net/http"
	"slices"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func position(r *web.Request) (models.GamePlayer, *web.Response) {
	game, err := model.FromRoute[models.Game](r)
	if err != nil {
		return models.GamePlayer{}, web.Fail(err)
	}
	p, err := model.Query[models.GamePlayer]().WhereEq("game_id", game.ID).WhereEq("user_id", models.CurrentUser(r).ID).First(r)
	if err != nil {
		return p, web.Fail(err)
	}
	if game.StartedAt == nil || p.TribeID == nil || p.Status != models.PlayerActive {
		return p, web.Abort(http.StatusForbidden)
	}
	return p, nil
}

type Towns struct {
	First  int64 `json:"first"`
	Second int64 `json:"second"`
}

func (f *Towns) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.First, rule.Required), rule.Field(&f.Second, rule.Required))
}

func Store(r *web.Request) *web.Response {
	p, failure := position(r)
	if failure != nil {
		return failure
	}
	form, err := r.Validate[Towns]()
	if err != nil {
		return web.Fail(err)
	}
	if p.FirstTownID != nil {
		return web.Invalid("first", "Your towns have already been placed.")
	}
	assets, err := actions.PlayerAssets(r, p)
	if err != nil {
		return web.Fail(err)
	}
	for field, id := range map[string]int64{"first": form.First, "second": form.Second} {
		if !slices.ContainsFunc(assets.Sites, func(s actions.TownSite) bool { return s.ID == id }) {
			return web.Invalid(field, "Choose a hex within three hexes of your city.")
		}
	}
	n, err := db.Table("game_players").WhereEq("id", p.ID).WhereEq("status", models.PlayerActive).WhereNull("first_town_id").Update(r, db.Values{"first_town_id": form.First, "second_town_id": form.Second, "updated_at": date.Now(r)})
	if err != nil {
		return web.Fail(err)
	}
	if n == 0 {
		return web.Invalid("first", "Town placement is no longer available.")
	}
	return web.RedirectRoute("games.show", p.GameID)
}

type Government struct {
	Government string `json:"government"`
}

func (f *Government) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Government, rule.Required, rule.In("Republican", "Despot")))
}

func Update(r *web.Request) *web.Response {
	p, failure := position(r)
	if failure != nil {
		return failure
	}
	form, err := r.Validate[Government]()
	if err != nil {
		return web.Fail(err)
	}
	n, err := db.Table("game_players").WhereEq("id", p.ID).WhereEq("status", models.PlayerActive).WhereEq("government", "Monarchy").Update(r, db.Values{"government": form.Government, "updated_at": date.Now(r)})
	if err != nil {
		return web.Fail(err)
	}
	if n == 0 {
		return web.Invalid("government", "You can only change government once.")
	}
	return web.RedirectRoute("games.show", p.GameID)
}
