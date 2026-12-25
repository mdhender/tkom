package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/dashboard"
	"app/handlers/invitationacceptances"
	"app/handlers/invitationexpirations"
	"app/handlers/invitations"
	"app/handlers/sessions"
	"app/handlers/welcome"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show)

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store)

		route.Get("/invitations/{token}", invitationacceptances.Show).Name("invitations.accept")
		route.Post("/invitations/{token}", invitationacceptances.Store)
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/logout", sessions.Destroy).Name("logout")
		route.Get("/dashboard", dashboard.Show).Name("dashboard")

		route.Get("/admin/invitations", invitations.Index).Name("admin.invitations.index")
		route.Post("/admin/invitations", invitations.Store)
		route.Delete("/admin/invitations/{invitation}", invitations.Destroy).Name("admin.invitations.destroy")
		route.Post("/admin/invitations/{invitation}/expiration", invitationexpirations.Store).Name("admin.invitations.expiration.store")
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
