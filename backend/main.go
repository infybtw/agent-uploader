package main

import (
	"log"
	"os"
	"path/filepath"
	"strings"

	"agent-uploader/internal/config"
	"agent-uploader/internal/handlers"
	"agent-uploader/internal/sse"
	"agent-uploader/internal/store"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

func main() {
	cfg := config.Load()

	st, err := store.New(cfg.DataDir)
	if err != nil {
		log.Fatalf("failed to initialize store: %v", err)
	}

	broker := sse.NewBroker()

	app := fiber.New(fiber.Config{
		AppName:                 "Agent Uploader",
		BodyLimit:               cfg.MaxUploadMB * 1024 * 1024,
		StreamRequestBody:       true,
		EnableTrustedProxyCheck: false,
	})

	app.Use(recover.New())
	app.Use(logger.New(logger.Config{
		Format: "${time} | ${status} | ${latency} | ${ip} | ${method} ${path}\n",
	}))
	app.Use(cors.New())

	h := handlers.New(cfg, st, broker)
	h.Register(app)

	// Serve built Vue SPA if present
	indexPath := filepath.Join(cfg.WebDir, "index.html")
	if _, err := os.Stat(indexPath); err == nil {
		app.Static("/", cfg.WebDir, fiber.Static{
			Compress: true,
		})
		app.Use(func(c *fiber.Ctx) error {
			if strings.HasPrefix(c.Path(), "/api/") {
				return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "not found"})
			}
			return c.SendFile(indexPath)
		})
	} else {
		log.Printf("frontend dist not found at %s; running API-only mode", cfg.WebDir)
	}

	addr := ":" + cfg.Port
	log.Printf("Agent Uploader listening on %s (data=%s, maxUploadMB=%d)", addr, cfg.DataDir, cfg.MaxUploadMB)
	if err := app.Listen(addr); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
