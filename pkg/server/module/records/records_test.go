package records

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
	"bindx/pkg/server/module/zones"

	"github.com/gofiber/fiber/v3"
)

func setupTestService(t *testing.T) (*Service, *zones.Service) {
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
	return NewService(database), zones.NewService(database)
}

func createTestZone(t *testing.T, zoneSvc *zones.Service) *models.Zone {
	t.Helper()
	z, err := zoneSvc.CreateZone(zones.CreateZoneInput{Name: "example.com", Type: models.ZoneTypeMaster, Config: "{}"})
	if err != nil {
		t.Fatalf("create zone: %v", err)
	}
	return z
}

func TestCreateRecord(t *testing.T) {
	recSvc, zoneSvc := setupTestService(t)
	zone := createTestZone(t, zoneSvc)

	r, err := recSvc.CreateRecord(CreateRecordInput{ZoneID: zone.ID, Name: "www", Type: models.RecordTypeA, Content: "192.0.2.1", TTL: 300, Priority: 0})
	if err != nil {
		t.Fatalf("CreateRecord: %v", err)
	}

	if r.ID <= 0 {
		t.Error("expected positive ID")
	}
	if r.ZoneID != zone.ID {
		t.Errorf("expected zone_id %d, got %d", zone.ID, r.ZoneID)
	}
	if r.Name != "www" {
		t.Errorf("expected name www, got %s", r.Name)
	}
	if r.Type != models.RecordTypeA {
		t.Errorf("expected type A, got %s", r.Type)
	}
	if r.Content != "192.0.2.1" {
		t.Errorf("expected content 192.0.2.1, got %s", r.Content)
	}
	if r.TTL != 300 {
		t.Errorf("expected TTL 300, got %d", r.TTL)
	}
}

func TestCreateRecord_InvalidType(t *testing.T) {
	recSvc, zoneSvc := setupTestService(t)
	zone := createTestZone(t, zoneSvc)

	_, err := recSvc.CreateRecord(CreateRecordInput{ZoneID: zone.ID, Name: "www", Type: "INVALID", Content: "data", TTL: 300, Priority: 0})
	if err == nil {
		t.Error("expected error for invalid record type")
	}
}

func TestCreateRecord_EmptyContent(t *testing.T) {
	recSvc, zoneSvc := setupTestService(t)
	zone := createTestZone(t, zoneSvc)

	_, err := recSvc.CreateRecord(CreateRecordInput{ZoneID: zone.ID, Name: "www", Type: models.RecordTypeA, Content: "", TTL: 300, Priority: 0})
	if err == nil {
		t.Error("expected error for empty content")
	}
}

func TestCreateRecord_DefaultTTL(t *testing.T) {
	recSvc, zoneSvc := setupTestService(t)
	zone := createTestZone(t, zoneSvc)

	r, err := recSvc.CreateRecord(CreateRecordInput{ZoneID: zone.ID, Name: "@", Type: models.RecordTypeNS, Content: "ns1.example.com.", TTL: 0, Priority: 0})
	if err != nil {
		t.Fatalf("CreateRecord: %v", err)
	}
	if r.TTL != 3600 {
		t.Errorf("expected default TTL 3600, got %d", r.TTL)
	}
}

func TestListRecords(t *testing.T) {
	recSvc, zoneSvc := setupTestService(t)
	zone := createTestZone(t, zoneSvc)

	recSvc.CreateRecord(CreateRecordInput{ZoneID: zone.ID, Name: "www", Type: models.RecordTypeA, Content: "192.0.2.1", TTL: 300, Priority: 0})
	recSvc.CreateRecord(CreateRecordInput{ZoneID: zone.ID, Name: "@", Type: models.RecordTypeMX, Content: "mail.example.com.", TTL: 3600, Priority: 10})

	records, err := recSvc.ListRecords(zone.ID)
	if err != nil {
		t.Fatalf("ListRecords: %v", err)
	}
	if len(records) != 2 {
		t.Errorf("expected 2 records, got %d", len(records))
	}
	// Sorted by name: "@" before "www"
	if records[0].Name != "@" {
		t.Errorf("expected @ first, got %s", records[0].Name)
	}
}

func TestGetRecord(t *testing.T) {
	recSvc, zoneSvc := setupTestService(t)
	zone := createTestZone(t, zoneSvc)
	created, _ := recSvc.CreateRecord(CreateRecordInput{ZoneID: zone.ID, Name: "www", Type: models.RecordTypeAAAA, Content: "2001:db8::1", TTL: 300, Priority: 0})

	found, err := recSvc.GetRecord(created.ID)
	if err != nil {
		t.Fatalf("GetRecord: %v", err)
	}
	if found.Content != "2001:db8::1" {
		t.Errorf("expected content, got %s", found.Content)
	}
}

func TestGetRecord_NotFound(t *testing.T) {
	recSvc, _ := setupTestService(t)
	_, err := recSvc.GetRecord(999)
	if err == nil {
		t.Error("expected error for nonexistent record")
	}
}

func TestUpdateRecord(t *testing.T) {
	recSvc, zoneSvc := setupTestService(t)
	zone := createTestZone(t, zoneSvc)
	created, _ := recSvc.CreateRecord(CreateRecordInput{ZoneID: zone.ID, Name: "www", Type: models.RecordTypeA, Content: "192.0.2.1", TTL: 300, Priority: 0})

	updated, err := recSvc.UpdateRecord(UpdateRecordInput{ID: created.ID, Name: "www2", Content: "192.0.2.2", TTL: 600, Priority: 5})
	if err != nil {
		t.Fatalf("UpdateRecord: %v", err)
	}
	if updated.Name != "www2" {
		t.Errorf("expected www2, got %s", updated.Name)
	}
	if updated.Content != "192.0.2.2" {
		t.Errorf("expected 192.0.2.2, got %s", updated.Content)
	}
	if updated.TTL != 600 {
		t.Errorf("expected TTL 600, got %d", updated.TTL)
	}
	if updated.Priority != 5 {
		t.Errorf("expected priority 5, got %d", updated.Priority)
	}
}

func TestDeleteRecord(t *testing.T) {
	recSvc, zoneSvc := setupTestService(t)
	zone := createTestZone(t, zoneSvc)
	created, _ := recSvc.CreateRecord(CreateRecordInput{ZoneID: zone.ID, Name: "www", Type: models.RecordTypeA, Content: "192.0.2.1", TTL: 300, Priority: 0})

	if err := recSvc.DeleteRecord(created.ID); err != nil {
		t.Fatalf("DeleteRecord: %v", err)
	}

	_, err := recSvc.GetRecord(created.ID)
	if err == nil {
		t.Error("expected error after deletion")
	}
}

// --- Handler tests ---

func setupTestApp(t *testing.T) (*fiber.App, *Service, *zones.Service) {
	t.Helper()
	recSvc, zoneSvc := setupTestService(t)
	app := fiber.New()
	RegisterHandlers(app, recSvc)
	return app, recSvc, zoneSvc
}

func TestCreateRecordHandler_Success(t *testing.T) {
	app, _, zoneSvc := setupTestApp(t)
	zone := createTestZone(t, zoneSvc)

	body := `{"name":"www","type":"A","content":"192.0.2.1","ttl":300}`
	url := "/api/v1/zones/" + strconv.FormatInt(zone.ID, 10) + "/records"
	req, _ := http.NewRequest("POST", url, strings.NewReader(body))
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

func TestCreateRecordHandler_InvalidType(t *testing.T) {
	app, _, zoneSvc := setupTestApp(t)
	zone := createTestZone(t, zoneSvc)

	body := `{"name":"www","type":"BAD","content":"data"}`
	url := "/api/v1/zones/" + strconv.FormatInt(zone.ID, 10) + "/records"
	req, _ := http.NewRequest("POST", url, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, _ := app.Test(req)
	if resp.StatusCode != 400 {
		t.Errorf("expected 400, got %d", resp.StatusCode)
	}
}

func TestListRecordsHandler(t *testing.T) {
	app, recSvc, zoneSvc := setupTestApp(t)
	zone := createTestZone(t, zoneSvc)
	recSvc.CreateRecord(CreateRecordInput{ZoneID: zone.ID, Name: "@", Type: models.RecordTypeA, Content: "192.0.2.1", TTL: 300, Priority: 0})

	url := "/api/v1/zones/" + strconv.FormatInt(zone.ID, 10) + "/records"
	req, _ := http.NewRequest("GET", url, nil)
	resp, _ := app.Test(req)

	if resp.StatusCode != 200 {
		t.Errorf("expected 200, got %d", resp.StatusCode)
	}

	var result map[string]any
	json.NewDecoder(resp.Body).Decode(&result)
	data := result["data"].(map[string]any)
	records := data["records"].([]any)
	if len(records) != 1 {
		t.Errorf("expected 1 record, got %d", len(records))
	}
}

func TestGetRecordHandler_NotFound(t *testing.T) {
	app, _, _ := setupTestApp(t)

	req, _ := http.NewRequest("GET", "/api/v1/records/999", nil)
	resp, _ := app.Test(req)
	if resp.StatusCode != 404 {
		t.Errorf("expected 404, got %d", resp.StatusCode)
	}
}

func TestDeleteRecordHandler(t *testing.T) {
	app, recSvc, zoneSvc := setupTestApp(t)
	zone := createTestZone(t, zoneSvc)
	rec, _ := recSvc.CreateRecord(CreateRecordInput{ZoneID: zone.ID, Name: "www", Type: models.RecordTypeA, Content: "192.0.2.1", TTL: 300, Priority: 0})

	url := "/api/v1/records/" + strconv.FormatInt(rec.ID, 10)
	req, _ := http.NewRequest("DELETE", url, nil)
	resp, _ := app.Test(req)
	if resp.StatusCode != 200 {
		t.Errorf("expected 200, got %d", resp.StatusCode)
	}
}
