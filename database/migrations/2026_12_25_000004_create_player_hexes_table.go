package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPlayerHexesTable(ctx context.Context) error {
	return schema.Create(ctx, "player_hexes", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("game_player_id").Constrained().CascadeOnDelete()
		table.ForeignID("hex_id").References("hexes").CascadeOnDelete()
		table.String("terrain")
		table.Boolean("frozen")
		table.Boolean("desert")
		table.Boolean("volcanic")
		table.Integer("last_seen_turn")
		table.Unique("game_player_id", "hex_id")
		table.Index("hex_id")
	})
}
