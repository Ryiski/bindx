package audit

import (
	"path/filepath"
	"testing"

	"bindx/pkg/db"
	models "bindx/pkg/db/models"
	"bindx/pkg/db/migrate"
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

func TestRecord(t *testing.T) {
	svc := setupTestService(t)

	_, err := svc.CreateEntry(CreateEntryInput{
		UserID:     1,
		Username:   "admin",
		Action:     models.ActionCreate,
		Resource:   "zone",
		ResourceID: "1",
		NewValue:   map[string]string{"name": "example.com"},
		IPAddress:  "127.0.0.1",
	})
	if err != nil {
		t.Fatalf("Record: %v", err)
	}

	entries, err := svc.List(ListAuditInput{Limit: 10, Offset: 0})
	if err != nil {
		t.Fatalf("List: %v", err)
	}

	if len(entries) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(entries))
	}

	e := entries[0]
	if e.Username != "admin" {
		t.Errorf("expected admin, got %s", e.Username)
	}
	if e.Action != models.ActionCreate {
		t.Errorf("expected create, got %s", e.Action)
	}
	if e.Resource != "zone" {
		t.Errorf("expected zone, got %s", e.Resource)
	}
	if e.ResourceID != "1" {
		t.Errorf("expected resource_id 1, got %s", e.ResourceID)
	}
	if e.NewValue != `{"name":"example.com"}` {
		t.Errorf("expected new_value JSON, got %s", e.NewValue)
	}
	if e.IPAddress != "127.0.0.1" {
		t.Errorf("expected ip, got %s", e.IPAddress)
	}
}

func TestRecord_MultipleEntries(t *testing.T) {
	svc := setupTestService(t)

	for i := 0; i < 5; i++ {
		svc.CreateEntry(CreateEntryInput{
			UserID:     1,
			Username:   "op",
			Action:     models.ActionCreate,
			Resource:   "record",
			ResourceID: "1",
			IPAddress:  "10.0.0.1",
		})
	}

	entries, err := svc.List(ListAuditInput{Limit: 3, Offset: 0})
	if err != nil {
		t.Fatalf("List: %v", err)
	}

	if len(entries) != 3 {
		t.Errorf("expected 3 entries (limit), got %d", len(entries))
	}
}

func TestListByResource(t *testing.T) {
	svc := setupTestService(t)

	svc.CreateEntry(CreateEntryInput{
		UserID: 1, Username: "admin", Action: models.ActionCreate,
		Resource: "zone", ResourceID: "example.com", IPAddress: "127.0.0.1",
	})
	svc.CreateEntry(CreateEntryInput{
		UserID: 1, Username: "admin", Action: models.ActionUpdate,
		Resource: "zone", ResourceID: "example.com", IPAddress: "127.0.0.1",
	})
	svc.CreateEntry(CreateEntryInput{
		UserID: 1, Username: "op", Action: models.ActionCreate,
		Resource: "zone", ResourceID: "other.com", IPAddress: "127.0.0.1",
	})

	entries, err := svc.ListByResource(ListByResourceInput{Resource: "zone", ResourceID: "example.com"})
	if err != nil {
		t.Fatalf("ListByResource: %v", err)
	}

	if len(entries) != 2 {
		t.Errorf("expected 2 entries for example.com, got %d", len(entries))
	}
	for _, e := range entries {
		if e.ResourceID != "example.com" {
			t.Errorf("expected resource_id example.com, got %s", e.ResourceID)
		}
	}
}

func TestRecord_WithPrevValue(t *testing.T) {
	svc := setupTestService(t)

	_, err := svc.CreateEntry(CreateEntryInput{
		UserID:     1,
		Username:   "admin",
		Action:     models.ActionUpdate,
		Resource:   "zone",
		ResourceID: "1",
		PrevValue:  map[string]string{"name": "old.example.com"},
		NewValue:   map[string]string{"name": "new.example.com"},
		IPAddress:  "127.0.0.1",
	})
	if err != nil {
		t.Fatalf("Record: %v", err)
	}

	entries, _ := svc.List(ListAuditInput{Limit: 1, Offset: 0})
	if len(entries) != 1 {
		t.Fatal("expected 1 entry")
	}

	e := entries[0]
	if e.PrevValue != `{"name":"old.example.com"}` {
		t.Errorf("expected prev_value, got %s", e.PrevValue)
	}
	if e.NewValue != `{"name":"new.example.com"}` {
		t.Errorf("expected new_value, got %s", e.NewValue)
	}
}

func TestMethodToAction(t *testing.T) {
	tests := []struct {
		method string
		want   models.Action
	}{
		{"POST", models.ActionCreate},
		{"PUT", models.ActionUpdate},
		{"PATCH", models.ActionUpdate},
		{"DELETE", models.ActionDelete},
		{"GET", ""},
		{"HEAD", ""},
		{"OPTIONS", ""},
	}

	for _, tt := range tests {
		got := models.MethodToAction(tt.method)
		if got != tt.want {
			t.Errorf("MethodToAction(%s) = %s, want %s", tt.method, got, tt.want)
		}
	}
}

func TestMarshalValue(t *testing.T) {
	tests := []struct {
		val  any
		want string
	}{
		{nil, ""},
		{"hello", `"hello"`},
		{42, "42"},
		{map[string]int{"a": 1}, `{"a":1}`},
	}

	for _, tt := range tests {
		got := marshalValue(tt.val)
		if got != tt.want {
			t.Errorf("marshalValue(%v) = %s, want %s", tt.val, got, tt.want)
		}
	}
}
