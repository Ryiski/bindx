package db

import (
	"path/filepath"
	"testing"
)

func TestOpen_InvalidDriver(t *testing.T) {
	_, err := Open("postgres", "host=localhost")
	if err == nil {
		t.Error("expected error for unsupported driver")
	}
}

func TestOpen_SQLite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.db")
	d, err := Open("sqlite", path)
	if err != nil {
		t.Fatalf("Open should succeed: %v", err)
	}
	defer d.Close()

	if err := d.Inner().Ping(); err != nil {
		t.Errorf("ping should succeed: %v", err)
	}
}

func TestClose(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.db")
	d, err := Open("sqlite", path)
	if err != nil {
		t.Fatalf("Open should succeed: %v", err)
	}

	if err := d.Close(); err != nil {
		t.Errorf("close should succeed: %v", err)
	}

	if err := d.Inner().Ping(); err == nil {
		t.Error("ping should fail after close")
	}
}
