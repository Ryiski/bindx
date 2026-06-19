package cli

import (
	"context"

	"bindx/pkg/config"
	"bindx/pkg/db"
	"bindx/pkg/db/migrate"

	"github.com/rs/zerolog/log"
	cli "github.com/urfave/cli/v3"
)

// migrateAction runs database migrations and exits.
func migrateAction(_ context.Context, cmd *cli.Command) error {
	cfg, err := config.Load(cmd.String("config"))
	if err != nil {
		log.Fatal().Err(err).Msg("failed to load config")
	}

	database, err := db.Open(cfg.Database.Driver, cfg.Database.Path)

	if err != nil {
		log.Fatal().Err(err).Msg("failed to open database")
	}

	defer database.Close()

	if err := migrate.Run(database.Inner()); err != nil {
		log.Fatal().Err(err).Msg("failed to run migrations")
	}

	log.Info().Msg("database migrated successfully")
	return nil
}
