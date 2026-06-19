package cli

import (
	"context"

	"bindx/pkg/config"
	"bindx/pkg/db"
	"bindx/pkg/db/migrate"
	"bindx/pkg/server"
	"bindx/pkg/server/module/audit"
	"bindx/pkg/server/module/auth"
	"bindx/pkg/server/module/records"
	"bindx/pkg/server/module/zones"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	cli "github.com/urfave/cli/v3"
)

// serveAction starts the BindX API server.
func serveAction(_ context.Context, cmd *cli.Command) error {
	if cmd.Bool("verbose") {
		zerolog.SetGlobalLevel(zerolog.DebugLevel)
	}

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

	log.Info().Msgf("BindX starting: host=%v, port=%v, db_driver=%v",
		cfg.Server.Host,
		cfg.Server.Port,
		cfg.Database.Driver,
	)

	authSvc := auth.NewService(database, cfg.Auth)
	auditSvc := audit.NewService(database)
	zoneSvc := zones.NewService(database)
	recordSvc := records.NewService(database)

	services := &server.Services{
		Auth:    authSvc,
		Audit:   auditSvc,
		Zones:   zoneSvc,
		Records: recordSvc,
	}

	srv := server.New(cfg, services)
	if err := srv.Start(); err != nil {
		log.Error().Err(err).Msg("server exited with error")
	}
	return nil
}
