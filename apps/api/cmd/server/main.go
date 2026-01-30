package main

import (
	"log"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/joho/godotenv"

	"github.com/opscribe/opscribe/internal/config"
	"github.com/opscribe/opscribe/internal/handlers"
)

func main() {
	// Load .env file if exists
	godotenv.Load()

	// Initialize config
	cfg := config.Load()

	// Create Fiber app
	app := fiber.New(fiber.Config{
		AppName: "Opscribe API",
	})

	// Middleware
	app.Use(logger.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: cfg.CorsOrigins,
		AllowHeaders: "Origin, Content-Type, Accept, Authorization",
	}))

	// Health check
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":  "ok",
			"version": "0.1.0",
		})
	})

	// API routes
	api := app.Group("/api")

	// Auth routes
	auth := api.Group("/auth")
	auth.Post("/register", handlers.Register)
	auth.Post("/login", handlers.Login)

	// Protected routes (will add middleware later)
	// api.Use(middleware.AuthRequired())

	// Organizations
	orgs := api.Group("/orgs")
	orgs.Get("/", handlers.ListOrganizations)
	orgs.Post("/", handlers.CreateOrganization)
	orgs.Get("/:id", handlers.GetOrganization)

	// Documents
	docs := api.Group("/docs")
	docs.Get("/", handlers.ListDocuments)
	docs.Post("/", handlers.CreateDocument)
	docs.Get("/:id", handlers.GetDocument)
	docs.Put("/:id", handlers.UpdateDocument)
	docs.Delete("/:id", handlers.DeleteDocument)

	// AI endpoints
	ai := api.Group("/ai")
	ai.Post("/chat", handlers.AIChat)

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("🚀 Opscribe API starting on port %s", port)
	log.Fatal(app.Listen(":" + port))
}
