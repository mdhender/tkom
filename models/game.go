package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/model"
)

type Game struct {
	model.Model

	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Description *string   `json:"description"`
	CreatedBy   int64     `json:"created_by"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	Players            []GamePlayer `json:"players,omitzero" model:"has_many"`
	ActivePlayers      []GamePlayer `json:"active_players,omitzero" model:"has_many,scope=Active"`
	ActivePlayersCount *int         `json:"active_players_count,omitzero" model:"count"`
	Masters            []GameMaster `json:"masters,omitzero" model:"has_many"`
	Hexes              []Hex        `json:"hexes,omitzero" model:"has_many"`
}

type PlayerStatus string

const (
	PlayerActive   PlayerStatus = "active"
	PlayerInactive PlayerStatus = "inactive"
)

// GamePlayer is an account's single position in a game. Positions are never
// deleted; a player who quits is marked inactive...
type GamePlayer struct {
	model.Model

	ID        int64        `json:"id"`
	GameID    int64        `json:"game_id"`
	UserID    int64        `json:"user_id"`
	Status    PlayerStatus `json:"status" db:",default"`
	CreatedAt time.Time    `json:"created_at"`
	UpdatedAt time.Time    `json:"updated_at"`

	Game *Game `json:"game,omitzero" model:"belongs_to"`
	User *User `json:"user,omitzero" model:"belongs_to"`
}

func (GamePlayer) Active(q *model.Builder[GamePlayer]) *model.Builder[GamePlayer] {
	return q.WhereEq("status", PlayerActive)
}

type GameMaster struct {
	model.Model

	ID        int64     `json:"id"`
	GameID    int64     `json:"game_id"`
	UserID    int64     `json:"user_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Game *Game `json:"game,omitzero" model:"belongs_to"`
	User *User `json:"user,omitzero" model:"belongs_to"`
}

func AdministerGames() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user != nil && user.IsAdmin)
	}
}

func ViewGame(game *Game) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		if user.IsAdmin {
			return nil
		}

		master, err := IsGameMaster(ctx, game.ID, user.ID)
		if err != nil {
			return err
		}
		if master {
			return nil
		}

		player, err := model.Query[GamePlayer]().
			WhereEq("game_id", game.ID).
			WhereEq("user_id", user.ID).
			Exists(ctx)
		if err != nil {
			return err
		}
		if !player {
			return auth.DenyAsNotFound()
		}

		return nil
	}
}

func ManageGame(game *Game) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		if err := ViewGame(game)(ctx, user); err != nil {
			return err
		}
		if user.IsAdmin {
			return nil
		}

		master, err := IsGameMaster(ctx, game.ID, user.ID)
		if err != nil {
			return err
		}

		return auth.Allow(master)
	}
}

func IsGameMaster(ctx context.Context, gameID, userID int64) (bool, error) {
	return model.Query[GameMaster]().
		WhereEq("game_id", gameID).
		WhereEq("user_id", userID).
		Exists(ctx)
}
