package cli

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"bindx/pkg/config"

	"github.com/goccy/go-yaml"
	"github.com/rs/zerolog/log"
	cli "github.com/urfave/cli/v3"
)

// setupAction creates the initial configuration file with default values.
func setupAction(_ context.Context, cmd *cli.Command) error {
	configPath := cmd.String("config")
	force := cmd.Bool("force")

	if _, err := os.Stat(configPath); err == nil && !force {
		return fmt.Errorf(
			"config file already exists at %s (use --force to overwrite)",
			configPath,
		)
	}

	dir := filepath.Dir(configPath)

	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("creating config directory: %w", err)
	}

	cfg := config.Default()
	data, err := yaml.Marshal(cfg)

	if err != nil {
		return fmt.Errorf("marshaling default config: %w", err)
	}

	if err := os.WriteFile(configPath, data, 0o644); err != nil {
		return fmt.Errorf("writing config file: %w", err)
	}

	fmt.Printf("config file created at %s\n", configPath)
	log.Info().Msgf("config file created at %s", configPath)
	return nil
}
