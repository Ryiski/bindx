package server

import (
	"bindx/pkg/jsend"
	"time"

	"github.com/gofiber/fiber/v3"
)

var startTime = time.Now()

// healthResponse is the JSON shape for health check responses.
type healthResponse struct {
	Status    string `json:"status"`
	Uptime    string `json:"uptime"`
	Version   string `json:"version"`
	Timestamp string `json:"timestamp"`
}

func (s *Server) handleHealth(c fiber.Ctx) error {
	return jsend.Success(healthResponse{
		Status:    "ok",
		Uptime:    time.Since(startTime).String(),
		Version:   "0.1.0",
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	}).JSON(c)
}
