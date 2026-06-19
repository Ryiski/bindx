// Package audit provides an audit log system for tracking all mutations
// in BindX. Every change is recorded with user, timestamp, action, and
// before/after values for future rollback support.
package audit

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"bindx/pkg/db"
	models "bindx/pkg/db/models"
	sqlc "bindx/pkg/db/sqlc"

	"github.com/gofiber/fiber/v3"
)

// Service records and queries audit log entries.
type Service struct {
	q  *sqlc.Queries
	db *db.DB
}

// NewService creates a new audit service.
func NewService(database *db.DB) *Service {
	return &Service{
		q:  sqlc.New(database.Inner()),
		db: database,
	}
}

// AuthMiddleware returns the authentication middleware pre-configured with
// the service's JWT secret. The server uses this instead of knowing the secret.
func (s *Service) AuditMiddleware() fiber.Handler {
	return Audit(s)
}

// Record writes an audit log entry.
func (s *Service) CreateEntry(input CreateEntryInput) (*models.AuditLog, error) {
	prevJSON := marshalValue(input.PrevValue)
	newJSON := marshalValue(input.NewValue)

	now := time.Now().UTC().Format(time.RFC3339)
	uid := input.UserID

	log, err := s.q.CreateAuditEntry(context.Background(), &sqlc.CreateAuditEntryParams{
		UserID:     &uid,
		Username:   input.Username,
		Action:     string(input.Action),
		Resource:   input.Resource,
		ResourceID: input.ResourceID,
		PrevValue:  &prevJSON,
		NewValue:   &newJSON,
		IpAddress:  input.IPAddress,
		CreatedAt:  now,
	})

	if err != nil {
		return nil, err
	}

	return models.AuditLogFromSQLC(log), nil
}

// List returns recent audit entries ordered by most recent first.
func (s *Service) List(input ListAuditInput) ([]models.AuditLog, error) {
	if input.Limit <= 0 {
		input.Limit = 50
	}

	results, err := s.q.ListAuditLog(context.Background(), &sqlc.ListAuditLogParams{
		Limit:  int64(input.Limit),
		Offset: int64(input.Offset),
	})

	if err != nil {
		return nil, fmt.Errorf("querying audit log: %w", err)
	}

	return models.AuditLogsFromSQLC(results), nil
}

// ListByResource returns audit entries for a specific resource.
func (s *Service) ListByResource(input ListByResourceInput) ([]models.AuditLog, error) {
	results, err := s.q.ListAuditLogByResource(context.Background(), &sqlc.ListAuditLogByResourceParams{
		Resource:   input.Resource,
		ResourceID: input.ResourceID,
	})
	if err != nil {
		return nil, fmt.Errorf("querying audit log by resource: %w", err)
	}

	return models.AuditLogsFromSQLC(results), nil
}

func marshalValue(v any) string {
	if v == nil {
		return ""
	}
	data, err := json.Marshal(v)
	if err != nil {
		return fmt.Sprintf("%v", v)
	}
	return string(data)
}

