package userroles

import (
	"log/slog"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type RoleChange struct {
	Role models.Role `json:"role"`
}

func (f *RoleChange) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Role, rule.Required, rule.In(models.RoleMember, models.RoleAdministrator)),
	)
}

func Update(r *web.Request) *web.Response {
	user, err := model.FromRoute[models.User](r)
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ChangeRole(&user)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[RoleChange]()
	if err != nil {
		return web.Fail(err)
	}

	user.IsAdmin = form.Role == models.RoleAdministrator
	if err := model.Save(r, &user); err != nil {
		return web.Fail(err)
	}

	admin := models.CurrentUser(r)
	slog.InfoContext(r, "Account role changed.",
		"admin_id", admin.ID, "admin_email", admin.Email,
		"user_id", user.ID, "user_email", user.Email,
		"role", form.Role, "ip", r.IP())

	if user.IsAdmin {
		inertia.Flash(r, "toast", user.Name+" is now an administrator.")
	} else {
		inertia.Flash(r, "toast", user.Name+" is now a member.")
	}

	return web.RedirectRoute("admin.users.index")
}
