package impersonations

import (
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	user, err := model.FromRoute[models.User](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ImpersonateUser(&user)); err != nil {
		return web.Fail(err)
	}

	if err := actions.Impersonate(r, &user); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("dashboard")
}

func Destroy(r *web.Request) *web.Response {
	if !actions.IsImpersonating(r) {
		return web.RedirectRoute("dashboard")
	}

	if err := actions.StopImpersonating(r); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("admin.users.index")
}
