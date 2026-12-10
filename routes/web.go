package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", func(*web.Request) *web.Response { return web.RedirectRoute("dashboard.default") })
	route.Get("/dashboard/default", func(r *web.Request) *web.Response { return inertia.Render("Reference/dashboard/default") }).Name("dashboard.default")
	route.Get("/dashboard/crm", func(r *web.Request) *web.Response { return inertia.Render("Reference/dashboard/crm") })
	route.Get("/dashboard/finance", func(r *web.Request) *web.Response { return inertia.Render("Reference/dashboard/finance") })
	route.Get("/dashboard/users", func(r *web.Request) *web.Response { return inertia.Render("Reference/dashboard/users") })
	route.Get("/dashboard/profile", func(r *web.Request) *web.Response { return inertia.Render("Reference/dashboard/profile") })
	route.Get("/auth/v1/login", func(r *web.Request) *web.Response { return inertia.Render("Reference/auth/v1/login") })
	route.Get("/dashboard/theme-studio", func(r *web.Request) *web.Response { return inertia.Render("Reference/dashboard/theme-studio") })

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
