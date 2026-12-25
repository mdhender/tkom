package actions

import (
	"log/slog"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// impersonatorKey holds the administrator's ID while they act as another account.
const impersonatorKey = "impersonator_id"

func IsImpersonating(r *web.Request) bool {
	return r.Session().Has(impersonatorKey)
}

// Impersonate logs the current administrator in as target, remembering the
// administrator so StopImpersonating can return to their account.
func Impersonate(r *web.Request, target *models.User) error {
	admin := models.CurrentUser(r)
	if err := auth.Login(r, target, false); err != nil {
		return err
	}

	r.Session().Put(impersonatorKey, admin.ID)
	slog.InfoContext(r, "Impersonation started.",
		"admin_id", admin.ID, "admin_email", admin.Email,
		"user_id", target.ID, "user_email", target.Email,
		"ip", r.IP())

	return nil
}

// StopImpersonating logs the administrator back in. If their account no
// longer exists, it logs out entirely.
func StopImpersonating(r *web.Request) error {
	id, _ := r.Session().Pull[int64](impersonatorKey)
	target := models.CurrentUser(r)
	attrs := []any{"admin_id", id, "user_id", target.ID, "user_email", target.Email, "ip", r.IP()}

	admin, err := model.Find[models.User](r, id)
	if db.IsNotFound(err) {
		slog.WarnContext(r, "Impersonation stopped; administrator no longer exists, logging out.", attrs...)

		return auth.LogoutCurrentDevice(r)
	}
	if err != nil {
		return err
	}

	if err := auth.Login(r, &admin, false); err != nil {
		return err
	}

	slog.InfoContext(r, "Impersonation stopped.", append(attrs, "admin_email", admin.Email)...)

	return nil
}
