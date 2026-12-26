package models

import (
	"fmt"
	"strings"

	"github.com/maloquacious/hexg"
	"go.laravel.com/model"
)

const (
	MapWidth  = 100
	MapHeight = 100
)

type Hex struct {
	model.Model

	ID       int64   `json:"id"`
	GameID   int64   `json:"game_id"`
	X        int     `json:"x"`
	Y        int     `json:"y"`
	Terrain  Terrain `json:"terrain"`
	Frozen   bool    `json:"frozen"`
	Desert   bool    `json:"desert"`
	Volcanic bool    `json:"volcanic"`

	Game *Game `json:"game,omitzero" model:"belongs_to"`
}

type PlayerHex struct {
	model.Model

	ID           int64   `json:"id"`
	GamePlayerID int64   `json:"game_player_id"`
	HexID        int64   `json:"hex_id"`
	Terrain      Terrain `json:"terrain"`
	Frozen       bool    `json:"frozen"`
	Desert       bool    `json:"desert"`
	Volcanic     bool    `json:"volcanic"`
	LastSeenTurn int     `json:"last_seen_turn"`

	GamePlayer *GamePlayer `json:"-" model:"belongs_to"`
	Hex        *Hex        `json:"-" model:"belongs_to"`
}

type Terrain string

const (
	Plains        Terrain = "plains"
	Forests       Terrain = "forests"
	Mountains     Terrain = "mountains"
	Hills         Terrain = "hills"
	ForestedHills Terrain = "forested hills"
	Wastelands    Terrain = "wastelands"
	Badlands              = Wastelands
	Lakes         Terrain = "lakes"
	Seas          Terrain = "seas"
)

func ParseTerrain(name string) (Terrain, error) {
	terrain := Terrain(strings.ToLower(strings.TrimSpace(name)))
	switch terrain {
	case Plains, Forests, Mountains, Hills, ForestedHills, Wastelands, Lakes, Seas:
		return terrain, nil
	case "badlands":
		return Wastelands, nil
	default:
		return "", fmt.Errorf("unknown terrain %q", name)
	}
}

var layout = hexg.NewLayout(hexg.OddQ, hexg.Point{}, hexg.Point{})

type Coord struct{ X, Y int }

func (c Coord) Valid() bool {
	return c.X >= 0 && c.X < MapWidth && c.Y >= 0 && c.Y < MapHeight
}

func (c Coord) cube() hexg.Hex {
	return layout.OffsetToCube(hexg.NewOffsetCoord(c.X, MapHeight-1-c.Y))
}

func (c Coord) Distance(other Coord) int {
	return c.cube().Distance(other.cube())
}

// Neighbor rejects unsupported directions and steps beyond the map.
func (c Coord) Neighbor(direction string) (Coord, bool) {
	if !c.Valid() {
		return Coord{}, false
	}
	var bearing hexg.Bearing
	switch strings.ToLower(strings.TrimSpace(direction)) {
	case "north", "n":
		bearing = hexg.North
	case "north-east", "ne":
		bearing = hexg.NorthEast
	case "south-east", "se":
		bearing = hexg.SouthEast
	case "south", "s":
		bearing = hexg.South
	case "south-west", "sw":
		bearing = hexg.SouthWest
	case "north-west", "nw":
		bearing = hexg.NorthWest
	default:
		return Coord{}, false
	}

	// hexg rows increase southward, while game Y increases northward.
	step, _ := layout.BearingToDirection(bearing)
	next := layout.CubeToOffset(c.cube().Neighbor(step))
	dest := Coord{next.Col, MapHeight - 1 - next.Row}
	return dest, dest.Valid()
}
