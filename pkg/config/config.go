package config

import (
	"errors"
	"fmt"
	"os"
	"time"

	"bindx/pkg/security"
	"bindx/pkg/utils/fs"

	"github.com/goccy/go-yaml"
)

type Duration time.Duration

func (d *Duration) UnmarshalText(text []byte) error {
	parsed, err := time.ParseDuration(string(text))
	if err != nil {
		return fmt.Errorf("invalid duration %q: %w", string(text), err)
	}
	*d = Duration(parsed)
	return nil
}

func (d Duration) Duration() time.Duration {
	return time.Duration(d)
}

func (d Duration) MarshalText() ([]byte, error) {
	return []byte(time.Duration(d).String()), nil
}

type Config struct {
	Server   ServerConfig   `yaml:"server"`
	Database DatabaseConfig `yaml:"database"`
	Bind     BindConfig     `yaml:"bind"`
	Auth     AuthConfig     `yaml:"auth"`
}

type ServerConfig struct {
	Host            string   `yaml:"host"`
	Port            int      `yaml:"port"`
	OriginWhiteList []string `yaml:"origin_white_list"`
	CookieSecret    string   `yaml:"cookie_secret"`
	ReadTimeout     Duration `yaml:"read_timeout"`
	WriteTimeout    Duration `yaml:"write_timeout"`
}

type DatabaseConfig struct {
	Driver string `yaml:"driver"`
	Path   string `yaml:"path"`
}

type BindConfig struct {
	ConfigDir      string `yaml:"config_dir"`
	ZoneDir        string `yaml:"zone_dir"`
	NamedCheckconf string `yaml:"named_checkconf"`
	NamedCheckzone string `yaml:"named_checkzone"`
	Rndc           string `yaml:"rndc"`
	RndcKey        string `yaml:"rndc_key"`
	NamedConfPath  string `yaml:"named_conf_path"`
}

type AuthConfig struct {
	SessionDuration Duration `yaml:"session_duration"`
	JWTSecret       string   `yaml:"jwt_secret"`
	BcryptCost      int      `yaml:"bcrypt_cost"`
}

func Default() Config {
	return Config{
		Server: ServerConfig{
			Host:            "127.0.0.1",
			Port:            8383,
			OriginWhiteList: []string{"http://localhost", "http://127.0.0.1"},
			CookieSecret:    security.RandomString(32),
			ReadTimeout:     Duration(10 * time.Second),
			WriteTimeout:    Duration(10 * time.Second),
		},
		Database: DatabaseConfig{
			Driver: "sqlite",
			Path:   fs.GetDBPath("bindx.db"),
		},
		Bind: BindConfig{
			ConfigDir:      "/etc/bind",
			ZoneDir:        "/etc/bind/zones",
			NamedCheckconf: "named-checkconf",
			NamedCheckzone: "named-checkzone",
			Rndc:           "rndc",
			RndcKey:        "/etc/bind/rndc.key",
			NamedConfPath:  "/etc/bind/named.conf",
		},
		Auth: AuthConfig{
			SessionDuration: Duration(24 * time.Hour),
			JWTSecret:       security.RandomString(32),
			BcryptCost:      12,
		},
	}
}

func Load(path string) (Config, error) {
	if path == "" {
		return Config{}, fmt.Errorf("no config file specified; run 'bindx setup' to create one")
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return Config{}, fmt.Errorf("config file not found at %s; run 'bindx setup' to create one", path)
		}
		return Config{}, fmt.Errorf("reading config file %s: %w", path, err)
	}

	cfg := Default()
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return Config{}, fmt.Errorf("parsing config file %s: %w", path, err)
	}

	return cfg, nil
}

func MustLoad(path string) Config {
	cfg, err := Load(path)
	if err != nil {
		panic(fmt.Sprintf("failed to load config: %v", err))
	}
	return cfg
}
