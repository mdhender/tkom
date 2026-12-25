package commands

import (
	"context"
	"errors"
	"strings"

	"go.laravel.com/console"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/models"
)

type CreateAdmin struct{}

func (*CreateAdmin) Name() string        { return "user:create-admin" }
func (*CreateAdmin) Description() string { return "Create a new administrator account" }

func (*CreateAdmin) Run(ctx context.Context, c *console.Console) error {
	name, err := c.Ask(ctx, "Name", console.Required())
	if err != nil {
		return err
	}
	email, err := c.Ask(ctx, "Email", console.Required())
	if err != nil {
		return err
	}
	password, err := c.Secret(ctx, "Password", console.Required())
	if err != nil {
		return err
	}
	confirm, err := c.Secret(ctx, "Confirm password", console.Required())
	if err != nil {
		return err
	}
	if password != confirm {
		return errors.New("passwords do not match")
	}

	input := struct{ Name, Email, Password string }{
		Name:     strings.TrimSpace(name),
		Email:    strings.ToLower(strings.TrimSpace(email)),
		Password: password,
	}
	failed, err := validation.Validate(ctx, &input,
		rule.Field(&input.Name, rule.Required, rule.Max(255)),
		rule.Field(&input.Email, rule.Required, rule.Email, rule.Max(255)),
		rule.Field(&input.Password, rule.Required, rule.Min(8), hash.Password),
	)
	if err != nil {
		return err
	}
	for _, messages := range failed.All() {
		return errors.New(messages[0])
	}

	hashed, err := hash.Make(ctx, password)
	if err != nil {
		return err
	}
	user := models.User{
		Name:            input.Name,
		Email:           input.Email,
		EmailVerifiedAt: new(date.Now(ctx)),
		Password:        hashed,
		IsAdmin:         true,
	}
	err = model.Create(ctx, &user)
	if db.IsUniqueViolation(err) {
		return errors.New("an account with this email address already exists")
	}
	if err != nil {
		return err
	}
	c.Success("Administrator created.")
	return nil
}
