package games

import (
	"slices"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type GameForm struct {
	Name        string  `json:"name"`
	Description *string `json:"description"`

	game *models.Game
}

func (f *GameForm) Rules() validation.Rules {
	unique := model.Unique[models.Game]()
	if f.game != nil {
		unique = unique.Ignore(*f.game)
	}

	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255), unique),
		rule.Field(&f.Description, rule.Max(5000)),
	)
}

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	games, err := actions.VisibleGames(r, user)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Games/Index", inertia.Props{"games": games})
}

func Create(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.AdministerGames()); err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Games/Create")
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.AdministerGames()); err != nil {
		return web.Fail(err)
	}

	var form GameForm
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	game := models.Game{
		Name:        form.Name,
		Description: form.Description,
		CreatedBy:   models.CurrentUser(r).ID,
	}
	if err := actions.CreateGame(r, &game); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Game created.")

	return web.RedirectRoute("games.show", &game)
}

type PlayerView struct {
	TribeID  *int                `json:"tribe_id,omitzero"`
	ID       int64               `json:"id"`
	UserID   int64               `json:"user_id"`
	Name     string              `json:"name"`
	Email    string              `json:"email,omitempty"`
	Status   models.PlayerStatus `json:"status"`
	JoinedAt time.Time           `json:"joined_at"`
}

type MasterView struct {
	ID     int64  `json:"id"`
	UserID int64  `json:"user_id"`
	Name   string `json:"name"`
	Email  string `json:"email,omitempty"`
}

type AccountOption struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

func Show(r *web.Request) *web.Response {
	game, err := model.FromRoute[models.Game](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ViewGame(&game)); err != nil {
		return web.Fail(err)
	}

	canManage, err := auth.Can(r, models.ManageGame(&game))
	if err != nil {
		return web.Fail(err)
	}
	canAdminister, err := auth.Can(r, models.AdministerGames())
	if err != nil {
		return web.Fail(err)
	}

	players, err := model.Query[models.GamePlayer]().
		With("user").
		WhereEq("game_id", game.ID).
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	masters, err := model.Query[models.GameMaster]().
		With("user").
		WhereEq("game_id", game.ID).
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	userID := models.CurrentUser(r).ID
	var mine *models.GamePlayer
	taken := make(map[int]bool)
	for _, p := range players {
		if p.UserID == userID {
			mine = &p
		}
		if p.TribeID != nil {
			taken[*p.TribeID] = true
		}
	}
	choosing := mine != nil && mine.Status == models.PlayerActive && mine.TribeID == nil
	if choosing && !canManage {
		players = []models.GamePlayer{*mine}
	}
	playerViews := make([]PlayerView, len(players))
	for i, p := range players {
		playerViews[i] = PlayerView{
			ID:       p.ID,
			UserID:   p.UserID,
			Name:     p.User.Name,
			Status:   p.Status,
			JoinedAt: p.CreatedAt,
		}
		if canManage {
			playerViews[i].Email = p.User.Email
			playerViews[i].TribeID = p.TribeID
		}
	}

	masterViews := make([]MasterView, len(masters))
	for i, m := range masters {
		masterViews[i] = MasterView{ID: m.ID, UserID: m.UserID, Name: m.User.Name}
		if canManage {
			masterViews[i].Email = m.User.Email
		}
	}

	props := inertia.Props{
		"game":    game,
		"players": playerViews,
		"masters": masterViews,
		"can": map[string]bool{
			"manage":     canManage,
			"administer": canAdminister,
		},
	}

	if canManage || mine != nil {
		tribes, err := actions.Tribes()
		if err != nil {
			return web.Fail(err)
		}
		if mine != nil && mine.TribeID != nil {
			if game.StartedAt != nil && mine.Status == models.PlayerActive {
				assets, err := actions.PlayerAssets(r, *mine)
				if err != nil {
					return web.Fail(err)
				}
				props["assets"] = assets
			}
			for _, tribe := range tribes {
				if tribe.ID == *mine.TribeID {
					props["myTribe"] = tribe
					break
				}
			}
		}
		if canManage {
			props["tribes"] = tribes
		}
		if choosing {
			props["availableTribes"] = slices.DeleteFunc(slices.Clone(tribes), func(t actions.Tribe) bool { return taken[t.ID] })
		}
	}
	if canManage {
		positions := db.Table("game_players").Select("user_id").WhereEq("game_id", game.ID)
		options, err := db.Table("users").Select("id", "name").WhereNotIn("id", positions).
			OrderBy("name").OrderBy("id").Get[AccountOption](r)
		if err != nil {
			return web.Fail(err)
		}
		props["availablePlayers"] = options
	}
	if canAdminister {
		assignments := db.Table("game_masters").Select("user_id").WhereEq("game_id", game.ID)
		options, err := db.Table("users").Select("id", "name").WhereNotIn("id", assignments).
			WhereEq("is_admin", false).OrderBy("name").OrderBy("id").Get[AccountOption](r)
		if err != nil {
			return web.Fail(err)
		}
		props["availableMasters"] = options
	}

	return inertia.Render("Games/Show", props)
}

func Edit(r *web.Request) *web.Response {
	game, err := model.FromRoute[models.Game](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ManageGame(&game)); err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Games/Edit", inertia.Props{"game": game})
}

func Update(r *web.Request) *web.Response {
	game, err := model.FromRoute[models.Game](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ManageGame(&game)); err != nil {
		return web.Fail(err)
	}

	form := GameForm{game: &game}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	if _, err := db.Table("games").WhereEq("id", game.ID).Update(r, db.Values{
		"name": form.Name, "description": form.Description, "updated_at": date.Now(r),
	}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Game updated.")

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

	if err := model.Delete(r, &game); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Game deleted.")

	return web.RedirectRoute("games.index")
}
