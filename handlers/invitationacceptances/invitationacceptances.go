package invitationacceptances

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type AcceptInvitation struct {
	Email    string `json:"email" transform:"lowercase"`
	Name     string `json:"name"`
	Password string `json:"password"`
}

func (f *AcceptInvitation) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password, rule.Confirmed),
	)
}

func Show(r *web.Request) *web.Response {
	token := r.PathValue("token")
	if _, err := findPendingInvitation(r, token); err != nil {
		return unavailable(err)
	}

	return inertia.Render("Invitations/Accept", inertia.Props{"token": token})
}

func Store(r *web.Request) *web.Response {
	invitation, err := findPendingInvitation(r, r.PathValue("token"))
	if err != nil {
		return unavailable(err)
	}

	form, err := r.Validate[AcceptInvitation]()
	if err != nil {
		return web.Fail(err)
	}

	limit := rate.PerMinute(5)
	key := fmt.Sprintf("invitation-email:%d", invitation.ID)

	if _, err := rate.Check(r, key, limit); err != nil {
		if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			return web.Fail(tooMany.On("email", "Too many attempts. Please wait :seconds seconds and try again."))
		}

		return web.Fail(err)
	}

	if form.Email != invitation.Email {
		if err := rate.Hit(r, key, limit); err != nil {
			return web.Fail(err)
		}

		return web.Invalid("email", "This email address does not match the invitation.")
	}

	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	now := date.Now(r)
	user, err := db.TransactionValue(r, func(ctx context.Context) (models.User, error) {
		user := models.User{
			Name:            form.Name,
			Email:           invitation.Email,
			EmailVerifiedAt: &now,
			Password:        hashed,
		}
		if err := model.Create(ctx, &user); err != nil {
			return models.User{}, err
		}

		invitation.AcceptedAt = &now
		if err := model.Save(ctx, &invitation); err != nil {
			return models.User{}, err
		}

		return user, nil
	})
	if db.IsUniqueViolation(err) {
		return web.Invalid("email", "An account with this email address already exists.")
	}
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Login(r, &user, false); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("dashboard")
}

var (
	errInvalidLink = errors.New("This invitation link is invalid.")
	errUnavailable = errors.New("This invitation has expired or has already been used.")
)

func unavailable(err error) *web.Response {
	status := http.StatusGone
	switch {
	case errors.Is(err, errInvalidLink):
		status = http.StatusNotFound
	case !errors.Is(err, errUnavailable):
		return web.Fail(err)
	}

	return inertia.Render("Invitations/Unavailable", inertia.Props{"message": err.Error()}).WithStatus(status)
}

func findPendingInvitation(r *web.Request, rawToken string) (models.Invitation, error) {
	invitation, err := model.Query[models.Invitation]().
		WhereEq("token_hash", models.HashInvitationToken(rawToken)).
		First(r)
	if db.IsNotFound(err) {
		return models.Invitation{}, errInvalidLink
	}
	if err != nil {
		return models.Invitation{}, err
	}

	if !invitation.IsPending(date.Now(r)) {
		return models.Invitation{}, errUnavailable
	}

	return invitation, nil
}
