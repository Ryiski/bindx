// Package records provides DNS record CRUD operations scoped within zones.
package records

import (
	"context"
	"fmt"
	"time"

	"bindx/pkg/db"
	"bindx/pkg/db/models"
	sqlc "bindx/pkg/db/sqlc"
)

// Service provides record CRUD operations backed by the database.
type Service struct {
	q  *sqlc.Queries
	db *db.DB
}

// NewService creates a new record service.
func NewService(database *db.DB) *Service {
	return &Service{
		q:  sqlc.New(database.Inner()),
		db: database,
	}
}

// CreateRecord inserts a new record into the given zone.
func (s *Service) CreateRecord(input CreateRecordInput) (*models.Record, error) {
	if !input.Type.Valid() {
		return nil, fmt.Errorf("invalid record type: %s", input.Type)
	}
	if input.Content == "" {
		return nil, fmt.Errorf("content is required")
	}
	if input.TTL <= 0 {
		input.TTL = 3600
	}

	now := time.Now().UTC().Format(time.RFC3339)
	result, err := s.q.CreateRecord(context.Background(), &sqlc.CreateRecordParams{
		ZoneID:    input.ZoneID,
		Name:      input.Name,
		Type:      string(input.Type),
		Content:   input.Content,
		Ttl:       int64(input.TTL),
		Priority:  int64(input.Priority),
		CreatedAt: now,
		UpdatedAt: now,
	})
	if err != nil {
		return nil, fmt.Errorf("creating record: %w", err)
	}

	return models.RecordFromSQLC(result), nil
}

// GetRecord retrieves a single record by ID.
func (s *Service) GetRecord(id int64) (*models.Record, error) {
	result, err := s.q.GetRecord(context.Background(), id)
	if err != nil {
		return nil, fmt.Errorf("record %d not found", id)
	}
	return models.RecordFromSQLC(result), nil
}

// ListRecords returns all records for a zone, ordered by name and type.
func (s *Service) ListRecords(zoneID int64) ([]models.Record, error) {
	results, err := s.q.ListRecordsByZone(context.Background(), zoneID)
	if err != nil {
		return nil, fmt.Errorf("listing records: %w", err)
	}
	return models.RecordsFromSQLC(results), nil
}

// UpdateRecord modifies an existing record's fields.
func (s *Service) UpdateRecord(input UpdateRecordInput) (*models.Record, error) {
	if input.Content == "" {
		return nil, fmt.Errorf("content is required")
	}

	now := time.Now().UTC().Format(time.RFC3339)
	result, err := s.q.UpdateRecord(context.Background(), &sqlc.UpdateRecordParams{
		Name:      input.Name,
		Content:   input.Content,
		Ttl:       int64(input.TTL),
		Priority:  int64(input.Priority),
		UpdatedAt: now,
		ID:        input.ID,
	})
	if err != nil {
		return nil, fmt.Errorf("updating record %d: %w", input.ID, err)
	}

	return models.RecordFromSQLC(result), nil
}

// DeleteRecord removes a record by ID.
func (s *Service) DeleteRecord(id int64) error {
	rows, err := s.q.DeleteRecord(context.Background(), id)
	if err != nil {
		return fmt.Errorf("deleting record %d: %w", id, err)
	}
	if rows == 0 {
		return fmt.Errorf("record %d not found", id)
	}
	return nil
}
