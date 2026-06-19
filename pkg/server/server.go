// Package server provides the HTTP API server for BindX.
// It sets up Fiber with middleware, routing, and graceful shutdown.
package server

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"slices"
	"syscall"
	"time"

	"bindx/pkg/config"
	"bindx/pkg/jsend"

	"bindx/pkg/server/module/audit"
	"bindx/pkg/server/module/auth"
	"bindx/pkg/server/module/records"
	"bindx/pkg/server/module/zones"
	"bindx/pkg/utils"

	"github.com/bytedance/sonic"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/extractors"
	"github.com/gofiber/fiber/v3/middleware/compress"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/csrf"
	"github.com/gofiber/fiber/v3/middleware/earlydata"
	"github.com/gofiber/fiber/v3/middleware/encryptcookie"
	"github.com/gofiber/fiber/v3/middleware/helmet"
	"github.com/gofiber/fiber/v3/middleware/idempotency"
	"github.com/gofiber/fiber/v3/middleware/logger"
	"github.com/gofiber/fiber/v3/middleware/recover"
	"github.com/gofiber/fiber/v3/middleware/requestid"
	"github.com/rs/zerolog/log"
)

// Services holds the application services injected into the server.
type Services struct {
	Auth    *auth.Service
	Audit   *audit.Service
	Zones   *zones.Service
	Records *records.Service
}

// Server wraps the Fiber app and handles lifecycle.
type Server struct {
	app      *fiber.App
	cfg      config.ServerConfig
	services *Services
}

// New creates a new Server with the given configuration and services.
func New(cfg config.Config, services *Services) *Server {

	fiberConfig := fiber.Config{
		JSONEncoder:  sonic.Marshal,
		JSONDecoder:  sonic.Unmarshal,
		ReadTimeout:  cfg.Server.ReadTimeout.Duration(),
		WriteTimeout: cfg.Server.WriteTimeout.Duration(),
		ErrorHandler: defaultErrorHandler,
	}

	app := fiber.New(fiberConfig)

	app.Use(recover.New())

	app.Use(helmet.New())

	corsConfig := cors.Config{
		AllowOriginsFunc: func(origin string) bool {
			fmt.Print(origin)
			return slices.Contains(cfg.Server.OriginWhiteList, origin)
		},
		AllowCredentials: true,
	}

	app.Use(cors.New(corsConfig))

	compressConfig := compress.Config{
		Level: compress.LevelBestSpeed,
	}

	app.Use(compress.New(compressConfig))

	requestidConfig := requestid.Config{
		Header: "X-Request-Id",
	}

	app.Use(requestid.New(requestidConfig))

	idempotencyConfig := idempotency.Config{
		Lifetime: 42 * time.Minute,
	}

	app.Use(idempotency.New(idempotencyConfig))

	csrfConfig := csrf.Config{
		Extractor:      extractors.FromHeader(csrf.HeaderName),
		CookieSameSite: "Lax",
		CookieSecure:   true,
		CookieHTTPOnly: false,
		TrustedOrigins: cfg.Server.OriginWhiteList,
		ErrorHandler: func(c fiber.Ctx, err error) error {
			return jsend.Error(jsend.ErrCsrf).JSON(c)
		},
	}

	// app.Use(csrf.New(csrfConfig))

	if !utils.IsZero(cfg.Server.CookieSecret) {
		encryptcookieConfig := encryptcookie.Config{
			Key:    cfg.Server.CookieSecret,
			Except: []string{csrfConfig.CookieName},
		}

		app.Use(encryptcookie.New(encryptcookieConfig))
	}

	loggerConfig := logger.Config{
		Format:   "${time}: ${pid} ${locals:requestid} ${status} - ${method} ${path} ${latency}\n",
		TimeZone: "UTC",
	}

	app.Use(logger.New(loggerConfig))

	// app.Use(middleware.AuthMiddleware(services))

	earlydataConfig := earlydata.Config{
		IsEarlyData: func(c fiber.Ctx) bool {
			return c.Get(earlydata.DefaultHeaderName) == earlydata.DefaultHeaderTrueValue
		},
		AllowEarlyData: func(c fiber.Ctx) bool {
			return fiber.IsMethodSafe(c.Method())
		},
		Error: fiber.ErrTooEarly,
	}

	app.Use(earlydata.New(earlydataConfig))

	s := &Server{
		app:      app,
		cfg:      cfg.Server,
		services: services,
	}

	s.registerRoutes()

	return s
}

// App returns the underlying Fiber app for testing or custom configuration.
func (s *Server) App() *fiber.App {
	return s.app
}

// Start begins listening and blocks until the server is shut down.
// It handles graceful shutdown on SIGINT and SIGTERM.
func (s *Server) Start() error {
	addr := fmt.Sprintf("%s:%d", s.cfg.Host, s.cfg.Port)

	errCh := make(chan error, 1)

	go func() {
		log.Info().Msgf("server starting: addr=%v", addr)
		if err := s.app.Listen(addr, fiber.ListenConfig{
			EnablePrefork:         false,
			DisableStartupMessage: true,
		}); err != nil {
			errCh <- err
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	select {
	case err := <-errCh:
		return fmt.Errorf("server error: %w", err)
	case sig := <-quit:
		log.Info().Msgf("shutting down signal=%v", sig.String())
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := s.app.ShutdownWithContext(ctx); err != nil {
		return fmt.Errorf("shutdown error: %w", err)
	}

	log.Info().Msg("server stopped gracefully")
	return nil
}

// Shutdown gracefully stops the server. Useful for testing.
func (s *Server) Shutdown() error {
	return s.app.Shutdown()
}

func (s *Server) registerRoutes() {
	// --- Public routes (no auth required) ---
	s.app.Get("/health", s.handleHealth)
	s.app.Get("/api/health", s.handleHealth)

	s.app.Get("/api/v1", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"name":    "BindX",
			"version": "0.1.0",
		})
	})

	// Auth routes (login/register are public)
	if s.services != nil && s.services.Auth != nil {
		auth.RegisterPublicHandlers(s.app, s.services.Auth)
	}

	// --- Protected routes ---
	if s.services != nil {
		protected := s.app.Group("/api/v1")
		protected.Use(s.services.Auth.AuthMiddleware())

		// Auth routes that require authentication
		if s.services.Auth != nil {
			auth.RegisterProtectedHandlers(s.app, s.services.Auth)
		}

		// Audit middleware on protected mutating routes
		if s.services.Audit != nil {
			protected.Use(s.services.Audit.AuditMiddleware())
			audit.RegisterHandlers(s.app, s.services.Audit)
		}

		// Zone management
		if s.services.Zones != nil {
			zones.RegisterHandlers(s.app, s.services.Zones)
		}

		// Record management
		if s.services.Records != nil {
			records.RegisterHandlers(s.app, s.services.Records)
		}
	}
}
