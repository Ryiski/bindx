package auth

import (
	"encoding/json"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"bindx/pkg/config"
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

	cfg := config.AuthConfig{
		SessionDuration: config.Duration(1 * time.Hour),
		JWTSecret:       "test-secret-key",
		BcryptCost:      4, // low cost for test speed
	}

	return NewService(database, cfg)
}

func TestPasswordHashing(t *testing.T) {
	hash, err := HashPassword("my-secret", 4)
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}

	if hash == "" {
		t.Error("expected non-empty hash")
	}
	if hash == "my-secret" {
		t.Error("hash should not be the plaintext password")
	}

	// Correct password
	if err := CheckPassword(hash, "my-secret"); err != nil {
		t.Errorf("expected match, got: %v", err)
	}

	// Wrong password
	if err := CheckPassword(hash, "wrong-password"); err == nil {
		t.Error("expected mismatch for wrong password")
	}
}

func TestCreateUser(t *testing.T) {
	svc := setupTestService(t)

	user, err := svc.CreateUser(CreateUserInput{Username: "alice", Email: "alice@example.com", Password: "password123", Role: models.RoleAdmin})
	if err != nil {
		t.Fatalf("CreateUser: %v", err)
	}

	if user.ID <= 0 {
		t.Error("expected positive ID")
	}
	if user.Username != "alice" {
		t.Errorf("expected username alice, got %s", user.Username)
	}
	if user.Role != models.RoleAdmin {
		t.Errorf("expected role admin, got %s", user.Role)
	}
	if !user.Active {
		t.Error("expected active user")
	}
	if user.PasswordHash == "" {
		t.Error("PasswordHash should be set (excluded from JSON via json:\"-\" tag)")
	}
}

func TestCreateUser_InvalidRole(t *testing.T) {
	svc := setupTestService(t)

	_, err := svc.CreateUser(CreateUserInput{Username: "bob", Email: "bob@example.com", Password: "password123", Role: "superuser"})
	if err == nil {
		t.Error("expected error for invalid role")
	}
}

func TestCreateUser_Duplicate(t *testing.T) {
	svc := setupTestService(t)

	_, err := svc.CreateUser(CreateUserInput{Username: "charlie", Email: "charlie@example.com", Password: "password123", Role: models.RoleViewer})
	if err != nil {
		t.Fatalf("first CreateUser: %v", err)
	}

	_, err = svc.CreateUser(CreateUserInput{Username: "charlie", Email: "charlie2@example.com", Password: "password123", Role: models.RoleViewer})
	if err == nil {
		t.Error("expected duplicate username error")
	}
}

func TestLogin(t *testing.T) {
	svc := setupTestService(t)

	_, err := svc.CreateUser(CreateUserInput{Username: "dave", Email: "dave@example.com", Password: "securepass", Role: models.RoleOperator})
	if err != nil {
		t.Fatalf("CreateUser: %v", err)
	}

	token, user, err := svc.Login(LoginInput{Username: "dave", Password: "securepass"})
	if err != nil {
		t.Fatalf("Login: %v", err)
	}

	if token == "" {
		t.Error("expected non-empty token")
	}
	if user.Username != "dave" {
		t.Errorf("expected username dave, got %s", user.Username)
	}

	// Verify token is valid
	claims, err := ParseToken(token, svc.cfg.JWTSecret)
	if err != nil {
		t.Fatalf("ParseToken: %v", err)
	}
	if claims.Username != "dave" {
		t.Errorf("expected claims username dave, got %s", claims.Username)
	}
	if claims.Role != models.RoleOperator {
		t.Errorf("expected role operator, got %s", claims.Role)
	}
}

func TestLogin_WrongPassword(t *testing.T) {
	svc := setupTestService(t)

	_, err := svc.CreateUser(CreateUserInput{Username: "eve", Email: "eve@example.com", Password: "correct", Role: models.RoleViewer})
	if err != nil {
		t.Fatalf("CreateUser: %v", err)
	}

	_, _, err = svc.Login(LoginInput{Username: "eve", Password: "wrong"})
	if err == nil {
		t.Error("expected login error for wrong password")
	}
}

func TestLogin_NonexistentUser(t *testing.T) {
	svc := setupTestService(t)

	_, _, err := svc.Login(LoginInput{Username: "nobody", Password: "password"})
	if err == nil {
		t.Error("expected login error for nonexistent user")
	}
}

func TestFindUser(t *testing.T) {
	svc := setupTestService(t)

	created, err := svc.CreateUser(CreateUserInput{Username: "frank", Email: "frank@example.com", Password: "password", Role: models.RoleViewer})
	if err != nil {
		t.Fatalf("CreateUser: %v", err)
	}

	found, err := svc.FindUser(created.ID)
	if err != nil {
		t.Fatalf("FindUser: %v", err)
	}
	if found.Username != "frank" {
		t.Errorf("expected frank, got %s", found.Username)
	}
}

func TestJWTToken(t *testing.T) {
	user := &models.User{
		ID:       42,
		Username: "testuser",
		Role:     models.RoleAdmin,
	}

	token, err := CreateToken(user, "secret-key", 1*time.Hour)
	if err != nil {
		t.Fatalf("CreateToken: %v", err)
	}

	claims, err := ParseToken(token, "secret-key")
	if err != nil {
		t.Fatalf("ParseToken: %v", err)
	}

	if claims.UserID != 42 {
		t.Errorf("expected UserID 42, got %d", claims.UserID)
	}
	if claims.Username != "testuser" {
		t.Errorf("expected Username testuser, got %s", claims.Username)
	}
	if claims.Role != models.RoleAdmin {
		t.Errorf("expected Role admin, got %s", claims.Role)
	}
}

func TestJWTToken_WrongSecret(t *testing.T) {
	user := &models.User{ID: 1, Username: "x", Role: models.RoleViewer}
	token, _ := CreateToken(user, "real-secret", 1*time.Hour)

	_, err := ParseToken(token, "wrong-secret")
	if err == nil {
		t.Error("expected error with wrong secret")
	}
}

func TestJWTToken_Expired(t *testing.T) {
	user := &models.User{ID: 1, Username: "x", Role: models.RoleViewer}
	token, _ := CreateToken(user, "secret", -1*time.Hour) // already expired

	_, err := ParseToken(token, "secret")
	if err == nil {
		t.Error("expected error for expired token")
	}
}

// --- Handler tests ---

func setupTestApp(t *testing.T) (*fiber.App, *Service) {
	t.Helper()
	svc := setupTestService(t)
	app := fiber.New()
	RegisterPublicHandlers(app, svc)
	RegisterProtectedHandlers(app, svc)
	return app, svc
}

func TestLoginHandler_Success(t *testing.T) {
	app, svc := setupTestApp(t)
	_, err := svc.CreateUser(CreateUserInput{Username: "gina", Email: "gina@example.com", Password: "mypassword", Role: models.RoleViewer})
	if err != nil {
		t.Fatalf("CreateUser: %v", err)
	}

	body := `{"username":"gina","password":"mypassword"}`
	req, _ := http.NewRequest("POST", "/api/v1/auth/login", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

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
	if result["status"] != "success" {
		t.Errorf("expected success, got %v", result["status"])
	}
	data := result["data"].(map[string]any)
	if data["token"] == "" {
		t.Error("expected token in response")
	}
}

func TestLoginHandler_InvalidCredentials(t *testing.T) {
	app, svc := setupTestApp(t)
	_, err := svc.CreateUser(CreateUserInput{Username: "hans", Email: "hans@example.com", Password: "correct", Role: models.RoleViewer})
	if err != nil {
		t.Fatalf("CreateUser: %v", err)
	}

	body := `{"username":"hans","password":"wrong"}`
	req, _ := http.NewRequest("POST", "/api/v1/auth/login", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 401 {
		t.Errorf("expected 401, got %d", resp.StatusCode)
	}
}

func TestLoginHandler_MissingFields(t *testing.T) {
	app, _ := setupTestApp(t)

	body := `{"username":""}`
	req, _ := http.NewRequest("POST", "/api/v1/auth/login", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 400 {
		t.Errorf("expected 400, got %d", resp.StatusCode)
	}
}

func TestRegisterHandler_Success(t *testing.T) {
	app, _ := setupTestApp(t)

	body := `{"username":"ivan","email":"ivan@example.com","password":"secure1234"}`
	req, _ := http.NewRequest("POST", "/api/v1/auth/register", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 201 {
		bodyBytes, _ := io.ReadAll(resp.Body)
		t.Errorf("expected 201, got %d: %s", resp.StatusCode, string(bodyBytes))
	}

	var result map[string]any
	json.NewDecoder(resp.Body).Decode(&result)

	if result["status"] != "success" {
		t.Errorf("expected success, got %v", result["status"])
	}
}

func TestRegisterHandler_ShortPassword(t *testing.T) {
	app, _ := setupTestApp(t)

	body := `{"username":"julia","email":"julia@example.com","password":"short"}`
	req, _ := http.NewRequest("POST", "/api/v1/auth/register", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 400 {
		t.Errorf("expected 400 for short password, got %d", resp.StatusCode)
	}
}

func TestMeHandler_Unauthenticated(t *testing.T) {
	app, _ := setupTestApp(t)

	req, _ := http.NewRequest("GET", "/api/v1/auth/me", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 401 {
		t.Errorf("expected 401, got %d", resp.StatusCode)
	}
}

// --- Middleware tests ---

func TestAuthenticate_NoHeader(t *testing.T) {
	app := fiber.New()
	secret := "test-secret"
	app.Use(Authenticate(secret))
	app.Get("/protected", func(c fiber.Ctx) error {
		return c.SendString("ok")
	})

	req, _ := http.NewRequest("GET", "/protected", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 401 {
		t.Errorf("expected 401, got %d", resp.StatusCode)
	}
}

func TestAuthenticate_InvalidFormat(t *testing.T) {
	app := fiber.New()
	app.Use(Authenticate("secret"))
	app.Get("/protected", func(c fiber.Ctx) error {
		return c.SendString("ok")
	})

	req, _ := http.NewRequest("GET", "/protected", nil)
	req.Header.Set("Authorization", "Basic abc123")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 401 {
		t.Errorf("expected 401, got %d", resp.StatusCode)
	}
}

func TestAuthenticate_ValidToken(t *testing.T) {
	user := &models.User{ID: 1, Username: "test", Role: models.RoleAdmin}
	token, _ := CreateToken(user, "my-secret", 1*time.Hour)

	app := fiber.New()
	app.Use(Authenticate("my-secret"))
	app.Get("/protected", func(c fiber.Ctx) error {
		claims := c.Locals("user").(*Claims)
		return c.JSON(claims)
	})

	req, _ := http.NewRequest("GET", "/protected", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		bodyBytes, _ := io.ReadAll(resp.Body)
		t.Errorf("expected 200, got %d: %s", resp.StatusCode, string(bodyBytes))
	}
}

func TestAuthenticate_ExpiredToken(t *testing.T) {
	user := &models.User{ID: 1, Username: "test", Role: models.RoleViewer}
	token, _ := CreateToken(user, "secret", -1*time.Hour)

	app := fiber.New()
	app.Use(Authenticate("secret"))
	app.Get("/protected", func(c fiber.Ctx) error {
		return c.SendString("ok")
	})

	req, _ := http.NewRequest("GET", "/protected", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, _ := app.Test(req)

	if resp.StatusCode != 401 {
		t.Errorf("expected 401 for expired token, got %d", resp.StatusCode)
	}
}

func TestOptionalAuth_NoHeader(t *testing.T) {
	app := fiber.New()
	app.Use(OptionalAuth("secret"))
	app.Get("/semi", func(c fiber.Ctx) error {
		if c.Locals("user") == nil {
			return c.SendString("anonymous")
		}
		return c.SendString("authenticated")
	})

	req, _ := http.NewRequest("GET", "/semi", nil)
	resp, _ := app.Test(req)

	bodyBytes, _ := io.ReadAll(resp.Body)
	if string(bodyBytes) != "anonymous" {
		t.Errorf("expected anonymous, got %s", string(bodyBytes))
	}
}

func TestOptionalAuth_WithToken(t *testing.T) {
	user := &models.User{ID: 1, Username: "opt", Role: models.RoleViewer}
	token, _ := CreateToken(user, "secret", 1*time.Hour)

	app := fiber.New()
	app.Use(OptionalAuth("secret"))
	app.Get("/semi", func(c fiber.Ctx) error {
		if c.Locals("user") == nil {
			return c.SendString("anonymous")
		}
		return c.SendString("authenticated")
	})

	req, _ := http.NewRequest("GET", "/semi", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, _ := app.Test(req)

	bodyBytes, _ := io.ReadAll(resp.Body)
	if string(bodyBytes) != "authenticated" {
		t.Errorf("expected authenticated, got %s", string(bodyBytes))
	}
}

func TestRequireRole_AdminAccess(t *testing.T) {
	user := &models.User{ID: 1, Username: "admin", Role: models.RoleAdmin}
	token, _ := CreateToken(user, "secret", 1*time.Hour)

	app := fiber.New()
	app.Use(Authenticate("secret"))
	app.Use(RequireRole(models.RoleAdmin))
	app.Get("/admin", func(c fiber.Ctx) error {
		return c.SendString("admin ok")
	})

	req, _ := http.NewRequest("GET", "/admin", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, _ := app.Test(req)

	if resp.StatusCode != 200 {
		t.Errorf("expected 200, got %d", resp.StatusCode)
	}
}

func TestRequireRole_ViewerDenied(t *testing.T) {
	user := &models.User{ID: 2, Username: "viewer", Role: models.RoleViewer}
	token, _ := CreateToken(user, "secret", 1*time.Hour)

	app := fiber.New()
	app.Use(Authenticate("secret"))
	app.Use(RequireRole(models.RoleAdmin))
	app.Get("/admin", func(c fiber.Ctx) error {
		return c.SendString("admin ok")
	})

	req, _ := http.NewRequest("GET", "/admin", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, _ := app.Test(req)

	if resp.StatusCode != 403 {
		t.Errorf("expected 403, got %d", resp.StatusCode)
	}
}

func TestRequireRole_MultipleRoles(t *testing.T) {
	user := &models.User{ID: 3, Username: "op", Role: models.RoleOperator}
	token, _ := CreateToken(user, "secret", 1*time.Hour)

	app := fiber.New()
	app.Use(Authenticate("secret"))
	app.Use(RequireRole(models.RoleAdmin, models.RoleOperator))
	app.Get("/manage", func(c fiber.Ctx) error {
		return c.SendString("operator ok")
	})

	req, _ := http.NewRequest("GET", "/manage", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, _ := app.Test(req)

	if resp.StatusCode != 200 {
		t.Errorf("expected 200 for operator in admin+operator list, got %d", resp.StatusCode)
	}
}

func TestRequireAdmin(t *testing.T) {
	user := &models.User{ID: 1, Username: "admin", Role: models.RoleAdmin}
	token, _ := CreateToken(user, "secret", 1*time.Hour)

	app := fiber.New()
	app.Use(Authenticate("secret"))
	app.Use(RequireAdmin())
	app.Get("/admin", func(c fiber.Ctx) error {
		return c.SendString("admin only")
	})

	req, _ := http.NewRequest("GET", "/admin", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, _ := app.Test(req)

	if resp.StatusCode != 200 {
		t.Errorf("expected 200 for admin, got %d", resp.StatusCode)
	}

	// Viewer should be denied
	viewer := &models.User{ID: 2, Username: "v", Role: models.RoleViewer}
	vToken, _ := CreateToken(viewer, "secret", 1*time.Hour)

	req2, _ := http.NewRequest("GET", "/admin", nil)
	req2.Header.Set("Authorization", "Bearer "+vToken)
	resp2, _ := app.Test(req2)

	if resp2.StatusCode != 403 {
		t.Errorf("expected 403 for viewer, got %d", resp2.StatusCode)
	}
}
