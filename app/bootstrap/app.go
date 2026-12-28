package bootstrap

import (
	"fmt"

	"banking-architecture/commands"
	"banking-architecture/database/migrations"
	"banking-architecture/database/seeders"
	"banking-architecture/jobs"
	"banking-architecture/routes"
	"banking-architecture/services"
	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/db/sqlite"
)

func Options() laravel.Options {
	env := config.ReadEnv(".")
	role := env.Value("BANKING_ROLE", "ada", validRole)
	return OptionsFor(env, role)
}

func OptionsFor(env *config.Env, role string) laravel.Options {
	return laravel.Options{
		Env: env,
		Configure: func(cfg *config.Config, env *config.Env) {
			cfg.Server.Host = env.String("APP_HOST", "127.0.0.1")
			if env.String("DATABASE_URL", "") != "" {
				cfg.Queue.Default = "database"
			}
		},
		Drivers:    []db.Driver{postgres.Driver, sqlite.Driver},
		Migrations: migrations.For(role),
		Seeders:    seeders.For(role),
		Routes: laravel.Routes{
			Health:    "/up",
			Web:       routes.Web(role),
			APIPrefix: "/",
			API:       routes.API(role),
		},
		Jobs:     jobs.All,
		Commands: commands.All,
		Schedule: commands.Schedule,
		Services: laravel.BuildServices(services.New),
	}
}

func validRole(value string) (string, error) {
	switch value {
	case "ada", "bima", "rail":
		return value, nil
	default:
		return "", fmt.Errorf("expected ada, bima, or rail")
	}
}
