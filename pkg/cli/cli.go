// Package cli provides the BindX command-line interface.
// It defines the root command and subcommands (serve, migrate, setup)
// using github.com/urfave/cli/v3.
package cli

import (
	"context"
	"os"

	"bindx/pkg/utils/fs"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	cli "github.com/urfave/cli/v3"
)

// Run builds the root command tree and runs the CLI. It is the single
// entry point called from cmd/main.go.
func Run() {
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr})
	zerolog.SetGlobalLevel(zerolog.InfoLevel)

	defaultConfigPath := fs.GetConfigPath("config.yaml")

	root := &cli.Command{
		Name:           "bindx",
		Usage:          "A modern control plane for BIND9 DNS",
		DefaultCommand: "start",
		Commands: []*cli.Command{
			{
				Name:  "start",
				Usage: "Start the BindX API server",
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:    "config",
						Aliases: []string{"c"},
						Usage:   "Path to configuration file",
						Value:   defaultConfigPath,
					},
					&cli.BoolFlag{
						Name:    "verbose",
						Aliases: []string{"v"},
						Usage:   "Enable debug logging",
					},
				},
				Action: serveAction,
			},
			{
				Name:  "migrate",
				Usage: "Run database migrations and exit",
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:    "config",
						Aliases: []string{"c"},
						Usage:   "Path to configuration file",
						Value:   defaultConfigPath,
					},
				},
				Action: migrateAction,
			},
			{
				Name:  "setup",
				Usage: "Create the initial configuration file with default values",
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:    "config",
						Aliases: []string{"c"},
						Usage:   "Path where the configuration file should be created",
						Value:   defaultConfigPath,
					},
					&cli.BoolFlag{
						Name:    "force",
						Aliases: []string{"f"},
						Usage:   "Overwrite an existing configuration file",
					},
				},
				Action: setupAction,
			},
		},
	}

	if err := root.Run(context.Background(), os.Args); err != nil {
		log.Fatal().Err(err).Msg("command failed")
	}
}
