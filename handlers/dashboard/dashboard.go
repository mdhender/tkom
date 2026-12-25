package dashboard

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Overview struct {
	Accounts           int           `json:"accounts"`
	JoinedThisWeek     int           `json:"joined_this_week"`
	Games              int           `json:"games"`
	ActivePlayers      int           `json:"active_players"`
	PendingInvitations int           `json:"pending_invitations"`
	ExpiringSoon       int           `json:"expiring_soon"`
	RecentUsers        []models.User `json:"recent_users"`
}

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	games, err := actions.VisibleGames(r, user)
	if err != nil {
		return web.Fail(err)
	}

	mine := make([]actions.GameSummary, 0, len(games))
	for _, game := range games {
		if game.IsMaster || game.PlayerStatus != nil {
			mine = append(mine, game)
		}
	}

	props := inertia.Props{"games": mine}

	if user.IsAdmin {
		overview, err := adminOverview(r)
		if err != nil {
			return web.Fail(err)
		}
		props["overview"] = overview
	}

	return inertia.Render("Dashboard", props)
}

func adminOverview(r *web.Request) (Overview, error) {
	now := date.Now(r)
	var overview Overview
	var err error

	overview.Accounts, err = model.Query[models.User]().Count(r)
	if err != nil {
		return Overview{}, err
	}

	overview.JoinedThisWeek, err = model.Query[models.User]().WhereGe("created_at", now.AddDate(0, 0, -7)).Count(r)
	if err != nil {
		return Overview{}, err
	}

	overview.Games, err = model.Query[models.Game]().Count(r)
	if err != nil {
		return Overview{}, err
	}

	overview.ActivePlayers, err = model.Query[models.GamePlayer]().
		WhereEq("status", models.PlayerActive).
		CountDistinct(r, "user_id")
	if err != nil {
		return Overview{}, err
	}

	pending := model.Query[models.Invitation]().WhereNull("accepted_at").WhereGt("expires_at", now)

	overview.PendingInvitations, err = pending.Count(r)
	if err != nil {
		return Overview{}, err
	}

	overview.ExpiringSoon, err = pending.WhereLe("expires_at", now.Add(48*time.Hour)).Count(r)
	if err != nil {
		return Overview{}, err
	}

	overview.RecentUsers, err = model.Query[models.User]().
		OrderByDesc("created_at").
		OrderByDesc("id").
		Limit(5).
		Get(r)
	if err != nil {
		return Overview{}, err
	}

	return overview, nil
}
