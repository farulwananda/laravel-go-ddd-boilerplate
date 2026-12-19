package bootstrap

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/mysql"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/middleware"
	"go.laravel.com/web"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/jobs"
	"app/listeners"
	"app/resources"
	"app/routes"
	"app/services"
	"app/shared/api"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			API:       routes.API,
			APIPrefix: "/api",
			Health:    "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Remove(middleware.SecurityHeaders{})
			m.Remove(middleware.TrustHosts{})
			m.Remove(middleware.HandleCORS{})
			m.Global.Append(api.SecurityHeaders{})
			m.Global.Append(api.TrustedHost{})
			m.Global.Append(api.CORSOrigin{})

			m.API.Prepend(api.NormalizeInput{})
		},
		Errors: web.Errors{Respond: api.RespondError},
		Views:  resources.Views,

		Drivers:    []db.Driver{mysql.Driver, sqlite.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Services: laravel.BuildServices(services.New),
	}
}
