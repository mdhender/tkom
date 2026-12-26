package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addStartingAssets(ctx context.Context) error {
	return schema.Alter(ctx, "game_players", func(table *schema.Blueprint) {
		table.String("government").Default("Monarchy")
		table.ForeignID("first_town_id").Nullable().References("hexes")
		table.ForeignID("second_town_id").Nullable().References("hexes")
	})
}
