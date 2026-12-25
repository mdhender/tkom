package seeders

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
)

const playerCount = 24

func users(ctx context.Context) error {
	password, err := hash.Make(ctx, "something.simple")
	if err != nil {
		return err
	}

	if err := seedUser(ctx, "medokh", password, true); err != nil {
		return err
	}

	for n := 1; n <= playerCount; n++ {
		if err := seedUser(ctx, fmt.Sprintf("player%02d", n), password, false); err != nil {
			return err
		}
	}

	return nil
}

func seedUser(ctx context.Context, name, password string, admin bool) error {
	_, _, err := model.FirstOrCreate[models.User](ctx,
		db.Values{"email": name + "@example.com"},
		db.Values{
			"name":              name,
			"password":          password,
			"is_admin":          admin,
			"email_verified_at": time.Now(),
		},
	)

	return err
}
