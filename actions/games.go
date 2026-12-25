package actions

import (
	"cmp"
	"context"
	"encoding/json/v2"
	"fmt"
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/notes"
)

type Tribe struct {
	ID     int    `json:"id"`
	Race   string `json:"race"`
	Name   string `json:"name"`
	Region string `json:"region"`
}

func Tribes() ([]Tribe, error) {
	var tribes []Tribe
	if err := json.Unmarshal(notes.TribalSetup, &tribes); err != nil {
		return nil, fmt.Errorf("load tribes: %w", err)
	}
	slices.SortFunc(tribes, func(a, b Tribe) int {
		return cmp.Or(cmp.Compare(a.Race, b.Race), cmp.Compare(a.Name, b.Name), cmp.Compare(a.Region, b.Region))
	})
	return tribes, nil
}

func CreateGame(ctx context.Context, game *models.Game) error {
	var tribes []struct {
		X                int    `json:"x"`
		Y                int    `json:"y"`
		PreferredTerrain string `json:"preferred_terrain"`
	}
	if err := json.Unmarshal(notes.TribalSetup, &tribes); err != nil {
		return fmt.Errorf("load tribal setup: %w", err)
	}

	const regionSize = 10
	var regions [models.MapHeight / regionSize][models.MapWidth / regionSize]models.Terrain
	for _, tribe := range tribes {
		start := models.Coord{X: tribe.X, Y: tribe.Y}
		if !start.Valid() {
			return fmt.Errorf("tribal start outside map: %v", start)
		}
		terrain, err := models.ParseTerrain(tribe.PreferredTerrain)
		if err != nil {
			return fmt.Errorf("tribal terrain at %v: %w", start, err)
		}
		regions[start.Y/regionSize][start.X/regionSize] = terrain
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Create(ctx, game); err != nil {
			return fmt.Errorf("create game: %w", err)
		}

		hexes := make([]models.Hex, 0, models.MapWidth*models.MapHeight)
		for y := range models.MapHeight {
			for x := range models.MapWidth {
				terrain := cmp.Or(regions[y/regionSize][x/regionSize], models.Plains)
				hexes = append(hexes, models.Hex{GameID: game.ID, X: x, Y: y, Terrain: terrain})
			}
		}
		if err := model.InsertMany(ctx, hexes); err != nil {
			return fmt.Errorf("create game map: %w", err)
		}
		return nil
	})
}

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
