package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestDefault(t *testing.T) {
	cfg := Default()

	if cfg.Server.Host != "127.0.0.1" {
		t.Errorf("expected host 127.0.0.1, got %s", cfg.Server.Host)
	}
	if cfg.Server.Port != 8383 {
		t.Errorf("expected port 8383, got %d", cfg.Server.Port)
	}
	if cfg.Server.ReadTimeout.Duration() != 10*time.Second {
		t.Errorf("expected read timeout 10s, got %v", cfg.Server.ReadTimeout.Duration())
	}
	if cfg.Database.Driver != "sqlite" {
		t.Errorf("expected driver sqlite, got %s", cfg.Database.Driver)
	}
	if cfg.Database.Path == "" {
		t.Error("expected non-empty database path")
	}
	if cfg.Database.Path == "./bindx.db" {
		t.Error("expected database path in user config/home directory, got ./bindx.db")
	}
	if cfg.Bind.NamedCheckconf != "named-checkconf" {
		t.Errorf("expected named-checkconf, got %s", cfg.Bind.NamedCheckconf)
	}
	if cfg.Auth.BcryptCost != 12 {
		t.Errorf("expected bcrypt cost 12, got %d", cfg.Auth.BcryptCost)
	}
	if cfg.Auth.SessionDuration.Duration() != 24*time.Hour {
		t.Errorf("expected session duration 24h, got %v", cfg.Auth.SessionDuration.Duration())
	}
	if len(cfg.Server.CookieSecret) != 32 {
		t.Errorf("expected cookie secret length 32, got %d", len(cfg.Server.CookieSecret))
	}
	if len(cfg.Auth.JWTSecret) != 32 {
		t.Errorf("expected jwt secret length 32, got %d", len(cfg.Auth.JWTSecret))
	}
}

func TestDuration_UnmarshalText(t *testing.T) {
	tests := []struct {
		input    string
		expected time.Duration
		wantErr  bool
	}{
		{"30s", 30 * time.Second, false},
		{"5m", 5 * time.Minute, false},
		{"12h", 12 * time.Hour, false},
		{"1h30m", 90 * time.Minute, false},
		{"bad", 0, true},
	}

	for _, tt := range tests {
		var d Duration
		err := d.UnmarshalText([]byte(tt.input))
		if tt.wantErr {
			if err == nil {
				t.Errorf("UnmarshalText(%q) expected error", tt.input)
			}
		} else {
			if err != nil {
				t.Errorf("UnmarshalText(%q) unexpected error: %v", tt.input, err)
			}
			if d.Duration() != tt.expected {
				t.Errorf("UnmarshalText(%q) = %v, want %v", tt.input, d.Duration(), tt.expected)
			}
		}
	}
}

func TestLoad_EmptyPath(t *testing.T) {
	_, err := Load("")
	if err == nil {
		t.Fatal("Load with empty path should return an error")
	}
}

func TestLoad_ValidFile(t *testing.T) {
	content := `
server:
  host: "0.0.0.0"
  port: 9090
  read_timeout: "30s"

database:
  driver: "sqlite"
  path: "/var/lib/bindx/bindx.db"

bind:
  config_dir: "/etc/bind/custom"
  named_checkconf: "/usr/sbin/named-checkconf"
  named_checkzone: "/usr/sbin/named-checkzone"

auth:
  session_duration: "12h"
  jwt_secret: "super-secret-key"
  bcrypt_cost: 14
`
	tmpfile := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(tmpfile, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(tmpfile)
	if err != nil {
		t.Fatalf("Load should succeed: %v", err)
	}

	if cfg.Server.Host != "0.0.0.0" {
		t.Errorf("expected host 0.0.0.0, got %s", cfg.Server.Host)
	}
	if cfg.Server.Port != 9090 {
		t.Errorf("expected port 9090, got %d", cfg.Server.Port)
	}
	if cfg.Server.ReadTimeout.Duration() != 30*time.Second {
		t.Errorf("expected read_timeout 30s, got %v", cfg.Server.ReadTimeout.Duration())
	}
	// Verify default for write_timeout is preserved
	if cfg.Server.WriteTimeout.Duration() != 10*time.Second {
		t.Errorf("expected default write_timeout 10s, got %v", cfg.Server.WriteTimeout.Duration())
	}

	if cfg.Database.Path != "/var/lib/bindx/bindx.db" {
		t.Errorf("expected db path, got %s", cfg.Database.Path)
	}

	if cfg.Bind.ConfigDir != "/etc/bind/custom" {
		t.Errorf("expected config dir, got %s", cfg.Bind.ConfigDir)
	}
	if cfg.Bind.NamedCheckconf != "/usr/sbin/named-checkconf" {
		t.Errorf("expected named-checkconf path, got %s", cfg.Bind.NamedCheckconf)
	}

	if cfg.Auth.SessionDuration.Duration() != 12*time.Hour {
		t.Errorf("expected session duration 12h, got %v", cfg.Auth.SessionDuration.Duration())
	}
	if cfg.Auth.JWTSecret != "super-secret-key" {
		t.Errorf("expected jwt secret, got %s", cfg.Auth.JWTSecret)
	}
	if cfg.Auth.BcryptCost != 14 {
		t.Errorf("expected bcrypt cost 14, got %d", cfg.Auth.BcryptCost)
	}
}

func TestLoad_MissingFile(t *testing.T) {
	_, err := Load("/nonexistent/path/config.yaml")
	if err == nil {
		t.Error("expected error for missing file")
	}
	if err != nil && !strings.Contains(err.Error(), "bindx setup") {
		t.Errorf("expected error to mention 'bindx setup', got: %v", err)
	}
}

func TestLoad_InvalidYAML(t *testing.T) {
	tmpfile := filepath.Join(t.TempDir(), "bad.yaml")
	if err := os.WriteFile(tmpfile, []byte(`this is: [not valid yaml: }}}`), 0644); err != nil {
		t.Fatal(err)
	}

	_, err := Load(tmpfile)
	if err == nil {
		t.Error("expected parse error for invalid YAML")
	}
}

func TestMustLoad_Panics(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Error("expected MustLoad to panic on missing file")
		}
	}()
	MustLoad("/nonexistent/path/config.yaml")
}

func TestMustLoad_Success(t *testing.T) {
	tmpfile := filepath.Join(t.TempDir(), "config.yaml")
	content := `server:
  host: "0.0.0.0"
`
	if err := os.WriteFile(tmpfile, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	cfg := MustLoad(tmpfile)
	if cfg.Server.Host != "0.0.0.0" {
		t.Errorf("expected host 0.0.0.0, got %s", cfg.Server.Host)
	}
}
