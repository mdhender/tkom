package actions

import (
	"cmp"
	"context"
	"encoding/json/v2"
	"fmt"
	"slices"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/notes"
)

// ObserveHexes records server-captured snapshots using the observation turn, even for delayed reports.
func ObserveHexes(ctx context.Context, playerID int64, turn int, hexes ...models.Hex) error {
	if turn < 0 {
		return fmt.Errorf("invalid observation turn %d", turn)
	}
	if len(hexes) == 0 {
		return nil
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		player, err := model.Find[models.GamePlayer](ctx, playerID)
		if err != nil {
			return fmt.Errorf("load observing player: %w", err)
		}

		ids := make([]int64, len(hexes))
		for i, h := range hexes {
			ids[i] = h.ID
		}
		count, err := model.Query[models.Hex]().WhereEq("game_id", player.GameID).WhereIn("id", ids).Count(ctx)
		if err != nil {
			return fmt.Errorf("check observed hexes: %w", err)
		}
		if count != len(ids) {
			return fmt.Errorf("expected distinct hexes belonging to game %d", player.GameID)
		}

		// Seven bindings per row must fit within SQLite's 32,766 parameter limit.
		for batch := range slices.Chunk(hexes, 4000) {
			rows := make([]models.PlayerHex, len(batch))
			for i, h := range batch {
				terrain, err := models.ParseTerrain(string(h.Terrain))
				if err != nil {
					return fmt.Errorf("observe hex %d: %w", h.ID, err)
				}
				rows[i] = models.PlayerHex{
					GamePlayerID: playerID, HexID: h.ID, LastSeenTurn: turn,
					Terrain: terrain, Frozen: h.Frozen, Desert: h.Desert, Volcanic: h.Volcanic,
				}
			}

			_, err = db.Exec(ctx, `
				INSERT INTO player_hexes (game_player_id, hex_id, terrain, frozen, desert, volcanic, last_seen_turn)
				VALUES ?
				ON CONFLICT (game_player_id, hex_id) DO UPDATE SET
					terrain = excluded.terrain, frozen = excluded.frozen, desert = excluded.desert,
					volcanic = excluded.volcanic, last_seen_turn = excluded.last_seen_turn
				WHERE excluded.last_seen_turn >= player_hexes.last_seen_turn`,
				db.Rows(rows, "game_player_id", "hex_id", "terrain", "frozen", "desert", "volcanic", "last_seen_turn"))
			if err != nil {
				return fmt.Errorf("record terrain observations: %w", err)
			}
		}
		return nil
	})
}

type MapHex struct {
	X            int            `json:"x"`
	Y            int            `json:"y"`
	Terrain      models.Terrain `json:"terrain"`
	Frozen       bool           `json:"frozen"`
	Desert       bool           `json:"desert"`
	Volcanic     bool           `json:"volcanic"`
	LastSeenTurn *int           `json:"last_seen_turn,omitzero"`
}

type TribeLocation struct {
	ID     int    `json:"id"`
	Name   string `json:"name"`
	Race   string `json:"race"`
	Player string `json:"player"`
	X      int    `json:"x"`
	Y      int    `json:"y"`
}

// TribeLocations places each player's tribe at its starting hex, since tribes do not move yet.
func TribeLocations(ctx context.Context, gameID int64) ([]TribeLocation, error) {
	var setup []TribeLocation
	if err := json.Unmarshal(notes.TribalSetup, &setup); err != nil {
		return nil, fmt.Errorf("load tribal setup: %w", err)
	}
	players, err := model.Query[models.GamePlayer]().With("user").
		WhereEq("game_id", gameID).WhereNotNull("tribe_id").Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("load tribe assignments: %w", err)
	}
	locations := make([]TribeLocation, 0, len(players))
	for _, p := range players {
		i := slices.IndexFunc(setup, func(t TribeLocation) bool { return t.ID == *p.TribeID })
		if i < 0 {
			return nil, fmt.Errorf("player %d holds unknown tribe %d", p.ID, *p.TribeID)
		}
		tribe := setup[i]
		tribe.Player = p.User.Name
		locations = append(locations, tribe)
	}
	slices.SortFunc(locations, func(a, b TribeLocation) int { return cmp.Compare(a.Name, b.Name) })
	return locations, nil
}

func MapHexes(ctx context.Context, gameID int64, user *models.User) ([]MapHex, error) {
	if user == nil {
		return nil, auth.DenyAsNotFound()
	}
	seeWorld := user.IsAdmin
	if !seeWorld {
		var err error
		seeWorld, err = models.IsGameMaster(ctx, gameID, user.ID)
		if err != nil {
			return nil, fmt.Errorf("check game master: %w", err)
		}
	}
	if seeWorld {
		return db.Select[MapHex](ctx, `SELECT x, y, terrain, frozen, desert, volcanic
			FROM hexes WHERE game_id = ? ORDER BY y, x`, gameID)
	}

	player, err := model.Query[models.GamePlayer]().WhereEq("game_id", gameID).WhereEq("user_id", user.ID).First(ctx)
	if err != nil {
		return nil, fmt.Errorf("load map position: %w", err)
	}
	return db.Select[MapHex](ctx, `SELECT h.x, h.y, p.terrain, p.frozen, p.desert, p.volcanic, p.last_seen_turn
		FROM player_hexes p JOIN hexes h ON h.id = p.hex_id
		WHERE p.game_player_id = ? AND h.game_id = ? ORDER BY h.y, h.x`, player.ID, gameID)
}
