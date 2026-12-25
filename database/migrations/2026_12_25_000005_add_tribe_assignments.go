package migrations

import (
	"context"
	"go.laravel.com/schema"
)

func addTribeAssignments(ctx context.Context) error {
	if err := schema.Alter(ctx, "games", func(table *schema.Blueprint) {
		table.Timestamp("started_at").Nullable()
	}); err != nil {
		return err
	}
	return schema.Alter(ctx, "game_players", func(table *schema.Blueprint) {
		table.Integer("tribe_id").Nullable()
		table.Unique("game_id", "tribe_id")
	})
}
