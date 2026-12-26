package actions

import (
	"context"
	"encoding/json/v2"
	"fmt"
	"slices"

	"go.laravel.com/db"

	"app/models"
	"app/notes"
)

type TownSite struct {
	ID       int64 `json:"id"`
	X        int   `json:"x"`
	Y        int   `json:"y"`
	Distance int   `json:"distance"`
}

type Army struct {
	Number   int `json:"number"`
	Soldiers int `json:"soldiers"`
}

type Settlement struct {
	Level    int       `json:"level"`
	Name     string    `json:"name"`
	Title    string    `json:"title"`
	Holdings string    `json:"holdings"`
	Castle   bool      `json:"castle"`
	Site     *TownSite `json:"site"`
	Armies   []Army    `json:"armies"`
}

type StartingAssets struct {
	Government  string       `json:"government"`
	Settlements []Settlement `json:"settlements"`
	Sites       []TownSite   `json:"sites"`
}

func PlayerAssets(ctx context.Context, p models.GamePlayer) (StartingAssets, error) {
	var setup []TribeLocation
	if err := json.Unmarshal(notes.TribalSetup, &setup); err != nil {
		return StartingAssets{}, fmt.Errorf("load tribal setup: %w", err)
	}
	i := slices.IndexFunc(setup, func(t TribeLocation) bool { return t.ID == *p.TribeID })
	if i < 0 {
		return StartingAssets{}, fmt.Errorf("unknown tribe %d", *p.TribeID)
	}
	home := models.Coord{X: setup[i].X, Y: setup[i].Y}
	sites, err := db.Select[TownSite](ctx, `SELECT id, x, y FROM hexes WHERE game_id = ? AND x BETWEEN ? AND ? AND y BETWEEN ? AND ? ORDER BY x, y`, p.GameID, home.X-3, home.X+3, home.Y-3, home.Y+3)
	if err != nil {
		return StartingAssets{}, fmt.Errorf("load town sites: %w", err)
	}

	assets := StartingAssets{Government: p.Government, Settlements: []Settlement{
		{Level: 3, Name: "Township", Title: "Provost", Holdings: "51–200", Armies: []Army{{1, 200}}},
		{Level: 4, Name: "Borough", Title: "Mayor", Holdings: "201–500", Armies: []Army{{2, 200}}},
		{Level: 6, Name: "City", Title: "Lord Mayor", Holdings: "1,001–3,000", Castle: true, Armies: []Army{{3, 200}, {4, 200}, {5, 500}}},
	}}
	for _, site := range sites {
		site.Distance = home.Distance(models.Coord{X: site.X, Y: site.Y})
		if site.Distance > 3 {
			continue
		}
		if site.Distance == 0 {
			assets.Settlements[2].Site = &site
		}
		if p.FirstTownID == nil {
			assets.Sites = append(assets.Sites, site)
		} else {
			if site.ID == *p.FirstTownID {
				assets.Settlements[0].Site = &site
			}
			if site.ID == *p.SecondTownID {
				assets.Settlements[1].Site = &site
			}
		}
	}
	return assets, nil
}
