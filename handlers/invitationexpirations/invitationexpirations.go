package invitationexpirations

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageInvitations()); err != nil {
		return web.Fail(err)
	}

	invitation, err := model.FromRoute[models.Invitation](r)
	if err != nil {
		return web.Fail(err)
	}

	now := date.Now(r)
	if !invitation.IsPending(now) {
		return web.Abortf(http.StatusConflict, "Only pending invitations can be expired.")
	}

	invitation.ExpiresAt = now
	if err := model.Save(r, &invitation); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Invitation expired.")

	return web.RedirectRoute("admin.invitations.index")
}
