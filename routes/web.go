package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/audits"
	"app/handlers/candidates"
	"app/handlers/roles"
	"app/handlers/signals"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/login", roles.Show).Name("login")
	route.Post("/role", roles.Store)
	route.Delete("/role", roles.Destroy)

	signedIn := route.Middleware(auth.Authenticate{})

	signedIn.Get("/", candidates.Index).Name("candidates.index")
	signedIn.Get("/signals/create", signals.Create).Name("signals.create")
	signedIn.Post("/signals", signals.Store).Name("signals.store")
	signedIn.Post("/signals/fixtures", signals.StoreFixtureHandler)

	signedIn.Get("/candidates/{candidate}", candidates.Show).Name("candidates.show")
	signedIn.Patch("/candidates/{candidate}", candidates.Update)
	signedIn.Post("/candidates/{candidate}/answer", candidates.Answer)
	signedIn.Post("/candidates/{candidate}/override", candidates.Override)
	signedIn.Post("/candidates/{candidate}/approve", candidates.Approve)
	signedIn.Post("/candidates/{candidate}/reject", candidates.Reject)
	signedIn.Post("/candidates/{candidate}/publish", candidates.Publish)

	signedIn.Get("/audit", audits.Index).Name("audits.index")

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
