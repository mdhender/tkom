package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createGamesTables(ctx context.Context) error {
	if err := schema.Create(ctx, "games", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Unique()
		table.Text("description").Nullable()
		table.ForeignID("created_by").References("users").CascadeOnDelete()
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "game_players", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("game_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("status").Default("active")
		table.Timestamps()

		table.Unique("game_id", "user_id")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "game_masters", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("game_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.Timestamps()

		table.Unique("game_id", "user_id")
	})
}
