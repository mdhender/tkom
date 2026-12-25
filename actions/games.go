package actions

import (
	"context"
	"fmt"

	"go.laravel.com/model"

	"app/models"
)

type GameSummary struct {
	models.Game

	IsMaster     bool                 `json:"is_master"`
	PlayerStatus *models.PlayerStatus `json:"player_status"`
}

// VisibleGames returns every game for administrators, and otherwise the games
// the user manages or holds a position in, each marked with the user's roles.
func VisibleGames(ctx context.Context, user *models.User) ([]GameSummary, error) {
	positions, err := model.Query[models.GamePlayer]().WhereEq("user_id", user.ID).Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("load positions: %w", err)
	}

	masteries, err := model.Query[models.GameMaster]().WhereEq("user_id", user.ID).Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("load game master assignments: %w", err)
	}

	status := make(map[int64]models.PlayerStatus, len(positions))
	ids := make([]int64, 0, len(positions)+len(masteries))
	for _, p := range positions {
		status[p.GameID] = p.Status
		ids = append(ids, p.GameID)
	}
	masters := make(map[int64]bool, len(masteries))
	for _, m := range masteries {
		masters[m.GameID] = true
		ids = append(ids, m.GameID)
	}

	query := model.Query[models.Game]().WithCount("active_players").OrderBy("name").OrderBy("id")
	if !user.IsAdmin {
		query = query.WhereIn("id", ids)
	}

	games, err := query.Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("load games: %w", err)
	}

	summaries := make([]GameSummary, len(games))
	for i, game := range games {
		summaries[i] = GameSummary{Game: game, IsMaster: masters[game.ID]}
		if s, ok := status[game.ID]; ok {
			summaries[i].PlayerStatus = &s
		}
	}

	return summaries, nil
}
