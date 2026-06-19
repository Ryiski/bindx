package auth

import (
	"context"
	"fmt"
	"time"

	"bindx/pkg/config"
	"bindx/pkg/db"
	"bindx/pkg/db/models"
	sqlc "bindx/pkg/db/sqlc"

	"github.com/gofiber/fiber/v3"
)

// Service provides authentication operations backed by the database.
type Service struct {
	q   *sqlc.Queries
	db  *db.DB
	cfg config.AuthConfig
}

// NewService creates a new auth service.
func NewService(database *db.DB, cfg config.AuthConfig) *Service {
	return &Service{
		q:   sqlc.New(database.Inner()),
		db:  database,
		cfg: cfg,
	}
}

// AuthMiddleware returns the authentication middleware pre-configured with
// the service's JWT secret. The server uses this instead of knowing the secret.
func (s *Service) AuthMiddleware() fiber.Handler {
	return Authenticate(s.cfg.JWTSecret)
}

// OptionalAuthMiddleware returns the optional auth middleware.
func (s *Service) OptionalAuthMiddleware() fiber.Handler {
	return OptionalAuth(s.cfg.JWTSecret)
}

// CreateUser inserts a new user with a hashed password.
func (s *Service) CreateUser(input CreateUserInput) (*models.User, error) {
	if !input.Role.Valid() {
		return nil, fmt.Errorf("invalid role: %s", input.Role)
	}

	hash, err := HashPassword(input.Password, s.cfg.BcryptCost)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC().Format(time.RFC3339)

	result, err := s.q.CreateUser(context.Background(), &sqlc.CreateUserParams{
		Username:     input.Username,
		Email:        input.Email,
		PasswordHash: hash,
		Role:         string(input.Role),
		CreatedAt:    now,
		UpdatedAt:    now,
	})

	if err != nil {
		if fes := db.ParseConstraintError(err); len(fes) > 0 {
			return nil, fes[0]
		}
		return nil, fmt.Errorf("creating user: %w", err)
	}

	return models.UserFromSQLC(result), nil
}

// Login verifies credentials and returns a JWT token.
func (s *Service) Login(input LoginInput) (string, *models.User, error) {
	user, err := s.findUserByUsername(input.Username)

	if err != nil {
		return "", nil, fmt.Errorf("invalid credentials")
	}

	if !user.Active {
		return "", nil, fmt.Errorf("account is disabled")
	}

	if err := CheckPassword(user.PasswordHash, input.Password); err != nil {
		return "", nil, fmt.Errorf("invalid credentials")
	}

	token, err := CreateToken(user, s.cfg.JWTSecret, s.cfg.SessionDuration.Duration())

	if err != nil {
		return "", nil, fmt.Errorf("creating token: %w", err)
	}

	return token, user, nil
}

// FindUser retrieves a user by ID.
func (s *Service) FindUser(id int64) (*models.User, error) {
	return s.findUserByID(id)
}

func (s *Service) findUserByUsername(username string) (*models.User, error) {
	result, err := s.q.GetUserByUsername(context.Background(), username)
	if err != nil {
		return nil, fmt.Errorf("user not found")
	}
	return models.UserFromSQLC(result), nil
}

func (s *Service) findUserByID(id int64) (*models.User, error) {
	result, err := s.q.GetUser(context.Background(), id)
	if err != nil {
		return nil, fmt.Errorf("user not found")
	}
	return models.UserFromSQLC(result), nil
}
