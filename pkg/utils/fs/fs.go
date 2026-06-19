package fs

import (
	"fmt"

	"os"
	"path/filepath"

	"github.com/rs/zerolog/log"
)

func IsFile(path string) error {
	s, err := os.Stat(path)

	if err != nil {
		return err
	}

	if s.IsDir() {
		return fmt.Errorf("'%s' is a directory, not a normal file", path)
	}

	return nil
}

func GetConfigPath(fileName string) string {
	dir, err := os.UserConfigDir()

	if err != nil {
		log.Fatal().Msgf("Failed to resolve config path: %v", err)
	}

	return filepath.Join(dir, "bindx", fileName)
}

func GetDBPath(fileName string) string {
	dir, err := os.UserConfigDir()

	if err != nil {
		log.Fatal().Msgf("Failed to resolve config path: %v", err)
	}

	return filepath.Join(dir, "bindx", fileName)
}
