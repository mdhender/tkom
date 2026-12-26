package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/dashboard"
	"app/handlers/gamemaps"
	"app/handlers/gamemasters"
	"app/handlers/gameplayers"
	"app/handlers/games"
	"app/handlers/gamestarts"
	"app/handlers/impersonations"
	"app/handlers/invitationacceptances"
	"app/handlers/invitationexpirations"
	"app/handlers/invitations"
	"app/handlers/sessions"
	"app/handlers/startingpositions"
	"app/handlers/tribeassignments"
	"app/handlers/userroles"
	"app/handlers/users"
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

		route.Get("/games", games.Index).Name("games.index")
		route.Get("/games/create", games.Create).Name("games.create")
		route.Post("/games", games.Store)
		route.Get("/games/{game}", games.Show).Name("games.show")
		route.Get("/games/{game}/map", gamemaps.Show).Name("games.map.show")
		route.Get("/games/{game}/edit", games.Edit).Name("games.edit")
		route.Patch("/games/{game}", games.Update)
		route.Delete("/games/{game}", games.Destroy).Name("games.destroy")

		route.Post("/games/{game}/players", gameplayers.Store).Name("games.players.store")
		route.Patch("/games/{game}/players/{player}", gameplayers.Update).Name("games.players.update")
		route.Delete("/games/{game}/players/{player}", gameplayers.Destroy)
		route.Post("/games/{game}/players/{player}/tribe", tribeassignments.Store)
		route.Delete("/games/{game}/players/{player}/tribe", tribeassignments.Destroy)
		route.Post("/games/{game}/start", gamestarts.Store)
		route.Post("/games/{game}/towns", startingpositions.Store)
		route.Patch("/games/{game}/government", startingpositions.Update)

		route.Post("/games/{game}/masters", gamemasters.Store).Name("games.masters.store")
		route.Delete("/games/{game}/masters/{master}", gamemasters.Destroy).Name("games.masters.destroy")

		route.Delete("/impersonation", impersonations.Destroy).Name("impersonation.destroy")

		route.Get("/admin/users", users.Index).Name("admin.users.index")
		route.Post("/admin/users/{user}/impersonation", impersonations.Store).Name("admin.users.impersonation.store")
		route.Patch("/admin/users/{user}/role", userroles.Update).Name("admin.users.role.update")

		route.Get("/admin/invitations", invitations.Index).Name("admin.invitations.index")
		route.Post("/admin/invitations", invitations.Store)
		route.Delete("/admin/invitations/{invitation}", invitations.Destroy).Name("admin.invitations.destroy")
		route.Post("/admin/invitations/{invitation}/expiration", invitationexpirations.Store).Name("admin.invitations.expiration.store")
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
