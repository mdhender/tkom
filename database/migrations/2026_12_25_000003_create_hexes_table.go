package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createHexesTable(ctx context.Context) error {
	return schema.Create(ctx, "hexes", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("game_id").Constrained().CascadeOnDelete()
		table.Integer("x")
		table.Integer("y")
		table.String("terrain")
		table.Boolean("frozen").Default(false)
		table.Boolean("desert").Default(false)
		table.Boolean("volcanic").Default(false)
		table.Unique("game_id", "x", "y")
	})
}
