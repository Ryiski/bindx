package server

import (
	"encoding/json"
	"io"
	"net/http"
	"testing"

	"bindx/pkg/config"

	"github.com/gofiber/fiber/v3"
)

func testServer(t *testing.T) *Server {
	t.Helper()
	cfg := config.Default()
	cfg.Server.Host = "127.0.0.1"
	cfg.Server.Port = 0
	cfg.Server.CookieSecret = "dGhpc2lzYXRlc3Rjb29raWVrZXlmb3IzMmJ5dGVzISE="
	return New(cfg, nil)
}

func TestHealthEndpoint(t *testing.T) {
	srv := testServer(t)
	defer srv.Shutdown()

	req, err := http.NewRequest("GET", "/health", nil)
	if err != nil {
		t.Fatal(err)
	}

	resp, err := srv.app.Test(req)
	if err != nil {
		t.Fatalf("test request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		t.Errorf("expected 200, got %d", resp.StatusCode)
	}

	// Response is wrapped in JSend success envelope
	var result struct {
		Status string         `json:"status"`
		Data   healthResponse `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if result.Status != "success" {
		t.Errorf("expected JSend success, got %s", result.Status)
	}
	if result.Data.Status != "ok" {
		t.Errorf("expected status ok, got %s", result.Data.Status)
	}
	if result.Data.Version != "0.1.0" {
		t.Errorf("expected version 0.1.0, got %s", result.Data.Version)
	}
	if result.Data.Uptime == "" {
		t.Error("expected non-empty uptime")
	}
}

func TestAPIHealthEndpoint(t *testing.T) {
	srv := testServer(t)
	defer srv.Shutdown()

	req, err := http.NewRequest("GET", "/api/health", nil)
	if err != nil {
		t.Fatal(err)
	}

	resp, err := srv.app.Test(req)
	if err != nil {
		t.Fatalf("test request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		t.Errorf("expected 200, got %d", resp.StatusCode)
	}
}

func TestAPIRoot(t *testing.T) {
	srv := testServer(t)
	defer srv.Shutdown()

	req, err := http.NewRequest("GET", "/api/v1", nil)
	if err != nil {
		t.Fatal(err)
	}

	resp, err := srv.app.Test(req)
	if err != nil {
		t.Fatalf("test request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		t.Errorf("expected 200, got %d", resp.StatusCode)
	}

	var body map[string]string
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if body["name"] != "BindX" {
		t.Errorf("expected name BindX, got %s", body["name"])
	}
}

func TestNotFound(t *testing.T) {
	srv := testServer(t)
	defer srv.Shutdown()

	req, err := http.NewRequest("GET", "/nonexistent", nil)
	if err != nil {
		t.Fatal(err)
	}

	resp, err := srv.app.Test(req)
	if err != nil {
		t.Fatalf("test request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 404 {
		t.Errorf("expected 404, got %d", resp.StatusCode)
	}
}

func TestFiberErrorHandler(t *testing.T) {
	app := fiber.New(fiber.Config{
		ErrorHandler: defaultErrorHandler,
	})

	// Route that triggers a Fiber error
	app.Get("/error", func(c fiber.Ctx) error {
		return fiber.NewError(422, "validation failed")
	})

	req, err := http.NewRequest("GET", "/error", nil)
	if err != nil {
		t.Fatal(err)
	}

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("test request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 422 {
		t.Errorf("expected 422, got %d", resp.StatusCode)
	}

	bodyBytes, _ := io.ReadAll(resp.Body)
	var body map[string]any
	json.Unmarshal(bodyBytes, &body)

	if body["status"] != "error" {
		t.Errorf("expected JSend error status, got %v", body["status"])
	}
	if body["code"] != "UNPROCESSABLE_ENTITY" {
		t.Errorf("expected code UNPROCESSABLE_ENTITY, got %v", body["code"])
	}
}

func TestFiberErrorCodeMapping(t *testing.T) {
	tests := []struct {
		code int
		want string
	}{
		{400, "BAD_REQUEST"},
		{401, "UNAUTHORIZED"},
		{403, "FORBIDDEN"},
		{404, "NOT_FOUND"},
		{405, "METHOD_NOT_ALLOWED"},
		{409, "CONFLICT"},
		{422, "UNPROCESSABLE_ENTITY"},
		{429, "TOO_MANY_REQUESTS"},
		{500, "INTERNAL_ERROR"},
		{503, "SERVICE_UNAVAILABLE"},
		{418, "ERROR"}, // unknown code
	}

	for _, tt := range tests {
		got := fiberErrorCode(tt.code)
		if got != tt.want {
			t.Errorf("fiberErrorCode(%d) = %s, want %s", tt.code, got, tt.want)
		}
	}
}
