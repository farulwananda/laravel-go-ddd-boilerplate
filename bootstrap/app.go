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
	"app/listeners"
	"app/resources"
	"app/routes"
	"app/services"
	"app/shared/api"
	"app/shared/messaging"
	"app/shared/smtp2go"
)

func Options() laravel.Options {
	var trustedProxies []string

	return laravel.Options{
		Configure: func(_ *config.Config, env *config.Env) {
			trustedProxies = env.List("TRUSTED_PROXIES")
		},
		Routes: laravel.Routes{
			API:       routes.API,
			APIPrefix: "/api",
			Health:    "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Proxies = trustedProxies

			m.Remove(middleware.SecurityHeaders{})
			m.Remove(middleware.TrustHosts{})
			m.Remove(middleware.HandleCORS{})
			m.Global.Append(api.SecurityHeaders{})
			m.Global.Append(api.TrustedHost{})
			m.Global.Append(api.CORSOrigin{})

			m.API.Prepend(api.NormalizeInput{})
		},
		Register: func(app *laravel.Registrar) error {
			app.Mailer("smtp2go", smtp2go.Transport{APIKey: app.Env().String("SMTP2GO_API_KEY")})

			return nil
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
		Jobs:      messaging.Jobs,

		Services: laravel.BuildServices(services.New),
	}
}
