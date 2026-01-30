package handlers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// ===== Organization Handlers =====

// ListOrganizations returns all organizations for the current user
func ListOrganizations(c *fiber.Ctx) error {
	// TODO: Get user from JWT context
	// TODO: Fetch orgs from database where user is member

	// Mock response
	orgs := []fiber.Map{
		{
			"id":   uuid.New().String(),
			"name": "Acme Corp",
			"slug": "acme-corp",
			"role": "admin",
		},
	}

	return c.JSON(fiber.Map{
		"organizations": orgs,
	})
}

// CreateOrganization creates a new organization
func CreateOrganization(c *fiber.Ctx) error {
	var req struct {
		Name string `json:"name"`
		Slug string `json:"slug"`
	}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}

	if req.Name == "" {
		return c.Status(400).JSON(fiber.Map{"error": "Name is required"})
	}

	// TODO: Save to database
	// TODO: Add current user as admin member

	org := fiber.Map{
		"id":   uuid.New().String(),
		"name": req.Name,
		"slug": req.Slug,
	}

	return c.Status(201).JSON(org)
}

// GetOrganization returns a single organization
func GetOrganization(c *fiber.Ctx) error {
	id := c.Params("id")

	// TODO: Fetch from database
	// TODO: Check user has access

	org := fiber.Map{
		"id":   id,
		"name": "Acme Corp",
		"slug": "acme-corp",
	}

	return c.JSON(org)
}
