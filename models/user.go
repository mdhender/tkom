package models

import (
	"context"
	"strconv"
	"time"

	"go.laravel.com/auth"
)

type User struct {
	ID              int64      `json:"id"`
	Name            string     `json:"name"`
	Email           string     `json:"email"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	Password        string     `json:"-"`
	IsAdmin         bool       `json:"is_admin" db:",default"`
	RememberToken   *string    `json:"-"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

var _ auth.Authenticatable = User{}

func (u User) AuthIdentifier() string {
	return strconv.FormatInt(u.ID, 10)
}

func (u User) AuthPassword() string {
	return u.Password
}

func (u User) AuthRememberToken() string {
	if u.RememberToken == nil {
		return ""
	}

	return *u.RememberToken
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}

func ManageUsers() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user != nil && user.IsAdmin)
	}
}

type Role string

const (
	RoleMember        Role = "member"
	RoleAdministrator Role = "administrator"
)

func ChangeRole(target *User) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user != nil && user.IsAdmin && user.ID != target.ID)
	}
}

func ImpersonateUser(target *User) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user != nil && user.IsAdmin && !target.IsAdmin)
	}
}
