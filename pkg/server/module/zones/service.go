// Package zones provides DNS zone CRUD operations for BindX.
package zones

import (
	"context"
	"fmt"
	"time"

	"bindx/pkg/db"
	"bindx/pkg/db/models"
	sqlc "bindx/pkg/db/sqlc"
)

// Service provides zone CRUD operations backed by the database.
type Service struct {
	q  *sqlc.Queries
	db *db.DB
}

// NewService creates a new zone service.
func NewService(database *db.DB) *Service {
	return &Service{
		q:  sqlc.New(database.Inner()),
		db: database,
	}
}

// CreateZone inserts a new zone.
func (s *Service) CreateZone(input CreateZoneInput) (*models.Zone, error) {
	if !input.Type.Valid() {
		return nil, fmt.Errorf("invalid zone type: %s", input.Type)
	}
	if input.Name == "" {
		return nil, fmt.Errorf("zone name is required")
	}
	if input.Config == "" {
		input.Config = "{}"
	}

	now := time.Now().UTC().Format(time.RFC3339)
	result, err := s.q.CreateZone(context.Background(), &sqlc.CreateZoneParams{
		Name:      input.Name,
		Type:      string(input.Type),
		Config:    input.Config,
		CreatedAt: now,
		UpdatedAt: now,
	})
	if err != nil {
		if fes := db.ParseConstraintError(err); len(fes) > 0 {
			return nil, fes[0]
		}
		return nil, fmt.Errorf("creating zone: %w", err)
	}

	return models.ZoneFromSQLC(result), nil
}

// GetZone retrieves a zone by ID.
func (s *Service) GetZone(id int64) (*models.Zone, error) {
	result, err := s.q.GetZone(context.Background(), id)
	if err != nil {
		return nil, fmt.Errorf("zone %d not found", id)
	}
	return models.ZoneFromSQLC(result), nil
}

// GetZoneByName retrieves a zone by name.
func (s *Service) GetZoneByName(name string) (*models.Zone, error) {
	result, err := s.q.GetZoneByName(context.Background(), name)
	if err != nil {
		return nil, fmt.Errorf("zone %s not found", name)
	}
	return models.ZoneFromSQLC(result), nil
}

// ListZones returns all zones, ordered by name.
func (s *Service) ListZones() ([]models.Zone, error) {
	results, err := s.q.ListZones(context.Background())
	if err != nil {
		return nil, fmt.Errorf("listing zones: %w", err)
	}
	return models.ZonesFromSQLC(results), nil
}

// UpdateZone updates a zone's type and config.
func (s *Service) UpdateZone(input UpdateZoneInput) (*models.Zone, error) {
	if !input.Type.Valid() {
		return nil, fmt.Errorf("invalid zone type: %s", input.Type)
	}

	now := time.Now().UTC().Format(time.RFC3339)
	result, err := s.q.UpdateZone(context.Background(), &sqlc.UpdateZoneParams{
		Type:      string(input.Type),
		Config:    input.Config,
		UpdatedAt: now,
		ID:        input.ID,
	})
	if err != nil {
		return nil, fmt.Errorf("updating zone %d: %w", input.ID, err)
	}

	return models.ZoneFromSQLC(result), nil
}

// DeleteZone removes a zone and cascades to its records.
func (s *Service) DeleteZone(id int64) error {
	rows, err := s.q.DeleteZone(context.Background(), id)
	if err != nil {
		return fmt.Errorf("deleting zone %d: %w", id, err)
	}
	if rows == 0 {
		return fmt.Errorf("zone %d not found", id)
	}
	return nil
}

// CountZones returns the total number of zones.
func (s *Service) CountZones() (int, error) {
	count, err := s.q.CountZones(context.Background())
	return int(count), err
}
