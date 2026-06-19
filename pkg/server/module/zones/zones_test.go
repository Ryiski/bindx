package zones

import (
	"encoding/json"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"bindx/pkg/db"
	"bindx/pkg/db/migrate"
	"bindx/pkg/db/models"

	"github.com/gofiber/fiber/v3"
)

func setupTestService(t *testing.T) *Service {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "test.db")
	database, err := db.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { database.Close() })

	if err := migrate.Run(database.Inner()); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return NewService(database)
}

func TestCreateZone(t *testing.T) {
	svc := setupTestService(t)

	zone, err := svc.CreateZone(CreateZoneInput{Name: "example.com", Type: models.ZoneTypeMaster, Config: `{"allow_transfer":["10.0.0.1"]}`})
	if err != nil {
		t.Fatalf("CreateZone: %v", err)
	}

	if zone.ID <= 0 {
		t.Error("expected positive ID")
	}
	if zone.Name != "example.com" {
		t.Errorf("expected example.com, got %s", zone.Name)
	}
	if zone.Type != models.ZoneTypeMaster {
		t.Errorf("expected master, got %s", zone.Type)
	}
	if !zone.Active {
		t.Error("expected active zone")
	}
}

func TestCreateZone_InvalidType(t *testing.T) {
	svc := setupTestService(t)
	_, err := svc.CreateZone(CreateZoneInput{Name: "bad.example.com", Type: models.ZoneType("hint"), Config: "{}"})
	if err == nil {
		t.Error("expected error for invalid zone type")
	}
}

func TestCreateZone_EmptyName(t *testing.T) {
	svc := setupTestService(t)
	_, err := svc.CreateZone(CreateZoneInput{Name: "", Type: models.ZoneTypeMaster, Config: "{}"})
	if err == nil {
		t.Error("expected error for empty name")
	}
}

func TestCreateZone_Duplicate(t *testing.T) {
	svc := setupTestService(t)
	_, err := svc.CreateZone(CreateZoneInput{Name: "example.com", Type: models.ZoneTypeMaster, Config: "{}"})
	if err != nil {
		t.Fatalf("first CreateZone: %v", err)
	}
	_, err = svc.CreateZone(CreateZoneInput{Name: "example.com", Type: models.ZoneTypeSlave, Config: "{}"})
	if err == nil {
		t.Error("expected duplicate name error")
	}
}

func TestGetZone(t *testing.T) {
	svc := setupTestService(t)
	created, _ := svc.CreateZone(CreateZoneInput{Name: "example.com", Type: models.ZoneTypeMaster, Config: "{}"})

	found, err := svc.GetZone(created.ID)
	if err != nil {
		t.Fatalf("GetZone: %v", err)
	}
	if found.Name != "example.com" {
		t.Errorf("expected example.com, got %s", found.Name)
	}
}

func TestGetZone_NotFound(t *testing.T) {
	svc := setupTestService(t)
	_, err := svc.GetZone(999)
	if err == nil {
		t.Error("expected error for nonexistent zone")
	}
}

func TestGetZoneByName(t *testing.T) {
	svc := setupTestService(t)
	svc.CreateZone(CreateZoneInput{Name: "example.com", Type: models.ZoneTypeMaster, Config: "{}"})

	found, err := svc.GetZoneByName("example.com")
	if err != nil {
		t.Fatalf("GetZoneByName: %v", err)
	}
	if found.Name != "example.com" {
		t.Errorf("expected example.com, got %s", found.Name)
	}
}

func TestListZones(t *testing.T) {
	svc := setupTestService(t)
	svc.CreateZone(CreateZoneInput{Name: "example.com", Type: models.ZoneTypeMaster, Config: "{}"})
	svc.CreateZone(CreateZoneInput{Name: "test.com", Type: models.ZoneTypeSlave, Config: "{}"})

	zones, err := svc.ListZones()
	if err != nil {
		t.Fatalf("ListZones: %v", err)
	}
	if len(zones) != 2 {
		t.Errorf("expected 2 zones, got %d", len(zones))
	}
	// Should be alphabetically sorted
	if zones[0].Name != "example.com" {
		t.Errorf("expected example.com first, got %s", zones[0].Name)
	}
}

func TestUpdateZone(t *testing.T) {
	svc := setupTestService(t)
	created, _ := svc.CreateZone(CreateZoneInput{Name: "example.com", Type: models.ZoneTypeMaster, Config: `{"old":"config"}`})

	updated, err := svc.UpdateZone(UpdateZoneInput{ID: created.ID, Type: models.ZoneTypeSlave, Config: `{"new":"config"}`})
	if err != nil {
		t.Fatalf("UpdateZone: %v", err)
	}
	if updated.Type != models.ZoneTypeSlave {
		t.Errorf("expected slave, got %s", updated.Type)
	}
	if updated.Config != `{"new":"config"}` {
		t.Errorf("expected new config, got %s", updated.Config)
	}
}

func TestDeleteZone(t *testing.T) {
	svc := setupTestService(t)
	created, _ := svc.CreateZone(CreateZoneInput{Name: "example.com", Type: models.ZoneTypeMaster, Config: "{}"})

	if err := svc.DeleteZone(created.ID); err != nil {
		t.Fatalf("DeleteZone: %v", err)
	}

	_, err := svc.GetZone(created.ID)
	if err == nil {
		t.Error("expected error after deletion")
	}
}

func TestDeleteZone_NotFound(t *testing.T) {
	svc := setupTestService(t)
	err := svc.DeleteZone(999)
	if err == nil {
		t.Error("expected error for nonexistent zone")
	}
}

// --- Handler tests ---

func setupTestApp(t *testing.T) (*fiber.App, *Service) {
	t.Helper()
	svc := setupTestService(t)
	app := fiber.New()
	RegisterHandlers(app, svc)
	return app, svc
}

func TestCreateZoneHandler_Success(t *testing.T) {
	app, _ := setupTestApp(t)

	body := `{"name":"example.com","type":"master"}`
	req, _ := http.NewRequest("POST", "/api/v1/zones", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 201 {
		t.Errorf("expected 201, got %d", resp.StatusCode)
	}
}

func TestCreateZoneHandler_InvalidType(t *testing.T) {
	app, _ := setupTestApp(t)

	body := `{"name":"example.com","type":"invalid"}`
	req, _ := http.NewRequest("POST", "/api/v1/zones", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, _ := app.Test(req)
	if resp.StatusCode != 400 {
		t.Errorf("expected 400, got %d", resp.StatusCode)
	}
}

func TestListZonesHandler(t *testing.T) {
	app, svc := setupTestApp(t)
	svc.CreateZone(CreateZoneInput{Name: "example.com", Type: models.ZoneTypeMaster, Config: "{}"})

	req, _ := http.NewRequest("GET", "/api/v1/zones", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		t.Errorf("expected 200, got %d", resp.StatusCode)
	}

	var result map[string]any
	json.NewDecoder(resp.Body).Decode(&result)
	data := result["data"].(map[string]any)
	zones := data["zones"].([]any)
	if len(zones) != 1 {
		t.Errorf("expected 1 zone, got %d", len(zones))
	}
}

func TestGetZoneHandler_NotFound(t *testing.T) {
	app, _ := setupTestApp(t)

	req, _ := http.NewRequest("GET", "/api/v1/zones/999", nil)
	resp, _ := app.Test(req)
	if resp.StatusCode != 404 {
		t.Errorf("expected 404, got %d", resp.StatusCode)
	}
}

func TestDeleteZoneHandler(t *testing.T) {
	app, svc := setupTestApp(t)
	zone, _ := svc.CreateZone(CreateZoneInput{Name: "example.com", Type: models.ZoneTypeMaster, Config: "{}"})

	url := "/api/v1/zones/" + strconv.FormatInt(zone.ID, 10)
	req, _ := http.NewRequest("DELETE", url, nil)
	resp, _ := app.Test(req)
	if resp.StatusCode != 200 {
		t.Errorf("expected 200, got %d", resp.StatusCode)
	}
}

func TestUpdateZoneHandler(t *testing.T) {
	app, svc := setupTestApp(t)
	zone, _ := svc.CreateZone(CreateZoneInput{Name: "example.com", Type: models.ZoneTypeMaster, Config: "{}"})

	url := "/api/v1/zones/" + strconv.FormatInt(zone.ID, 10)
	body := `{"type":"slave"}`
	req, _ := http.NewRequest("PUT", url, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, _ := app.Test(req)
	if resp.StatusCode != 200 {
		t.Errorf("expected 200, got %d", resp.StatusCode)
	}
}

