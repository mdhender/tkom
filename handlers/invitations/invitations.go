package invitations

import (
	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/urls"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type NewInvitation struct {
	Email string `json:"email" transform:"lowercase"`
}

func (NewInvitation) Authorize(r *web.Request) error {
	return auth.Authorize(r, models.ManageInvitations())
}

func (f *NewInvitation) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255), model.Unique[models.User]()),
	)
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageInvitations()); err != nil {
		return web.Fail(err)
	}

	invitations, err := model.Query[models.Invitation]().
		With("inviter").
		OrderByDesc("created_at").
		OrderByDesc("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	now := date.Now(r)
	for i := range invitations {
		invitations[i].Status = invitations[i].StatusAt(now)
	}

	return inertia.Render("Admin/Invitations/Index", inertia.Props{
		"invitations": invitations,
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewInvitation]()
	if err != nil {
		return web.Fail(err)
	}

	now := date.Now(r)

	pending, err := model.Query[models.Invitation]().
		WhereEq("email", form.Email).
		WhereNull("accepted_at").
		WhereGt("expires_at", now).
		Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if pending {
		return web.Invalid("email", "This email address already has a pending invitation.")
	}

	rawToken, tokenHash, err := models.GenerateInvitationToken()
	if err != nil {
		return web.Fail(err)
	}

	invitation := models.Invitation{
		Email:     form.Email,
		TokenHash: tokenHash,
		InvitedBy: models.CurrentUser(r).ID,
		ExpiresAt: now.Add(models.InvitationTTL),
	}
	if err := model.Create(r, &invitation); err != nil {
		return web.Fail(err)
	}

	link, err := urls.Route(r, "invitations.accept", "token", rawToken)
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "invitationLink", map[string]string{"email": invitation.Email, "url": link})

	return web.RedirectRoute("admin.invitations.index")
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageInvitations()); err != nil {
		return web.Fail(err)
	}

	invitation, err := model.FromRoute[models.Invitation](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &invitation); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Invitation deleted.")

	return web.RedirectRoute("admin.invitations.index")
}
