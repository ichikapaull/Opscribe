package handlers

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// ===== Document Handlers =====

// ListDocuments returns documents for an organization
func ListDocuments(c *fiber.Ctx) error {
	orgID := c.Query("org_id")
	parentID := c.Query("parent_id") // For folder navigation

	// TODO: Fetch from database with filters
	// TODO: Check user has read access

	_ = orgID
	_ = parentID

	// Mock response
	docs := []fiber.Map{
		{
			"id":           uuid.New().String(),
			"title":        "Nginx Installation Guide",
			"content_type": "markdown",
			"is_folder":    false,
			"tags":         []string{"linux", "nginx", "installation"},
			"updated_at":   time.Now().Format(time.RFC3339),
		},
		{
			"id":           uuid.New().String(),
			"title":        "Server Configurations",
			"content_type": "folder",
			"is_folder":    true,
			"tags":         []string{},
			"updated_at":   time.Now().Format(time.RFC3339),
		},
	}

	return c.JSON(fiber.Map{
		"documents": docs,
		"total":     len(docs),
	})
}

// CreateDocument creates a new document or folder
func CreateDocument(c *fiber.Ctx) error {
	var req struct {
		OrgID       string   `json:"org_id"`
		ParentID    *string  `json:"parent_id"`
		Title       string   `json:"title"`
		Content     string   `json:"content"`
		ContentType string   `json:"content_type"` // markdown, richtext
		IsFolder    bool     `json:"is_folder"`
		Tags        []string `json:"tags"`
	}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}

	if req.Title == "" {
		return c.Status(400).JSON(fiber.Map{"error": "Title is required"})
	}

	// Default content type
	if req.ContentType == "" {
		req.ContentType = "markdown"
	}

	// TODO: Save to database
	// TODO: Create initial version

	doc := fiber.Map{
		"id":           uuid.New().String(),
		"org_id":       req.OrgID,
		"parent_id":    req.ParentID,
		"title":        req.Title,
		"content":      req.Content,
		"content_type": req.ContentType,
		"is_folder":    req.IsFolder,
		"tags":         req.Tags,
		"created_at":   time.Now().Format(time.RFC3339),
		"updated_at":   time.Now().Format(time.RFC3339),
	}

	return c.Status(201).JSON(doc)
}

// GetDocument returns a single document with its content
func GetDocument(c *fiber.Ctx) error {
	id := c.Params("id")

	// TODO: Fetch from database
	// TODO: Check user has read access

	doc := fiber.Map{
		"id":           id,
		"title":        "Nginx Installation Guide",
		"content":      "# Nginx Installation\n\nThis guide covers installing Nginx on Ubuntu/Debian systems.\n\n## Prerequisites\n\n- Ubuntu 20.04+ or Debian 11+\n- Root access\n\n## Installation Steps\n\n```bash\nsudo apt update\nsudo apt install nginx\n```\n",
		"content_type": "markdown",
		"is_folder":    false,
		"tags":         []string{"linux", "nginx", "installation"},
		"created_at":   time.Now().Format(time.RFC3339),
		"updated_at":   time.Now().Format(time.RFC3339),
	}

	return c.JSON(doc)
}

// UpdateDocument updates a document's content
func UpdateDocument(c *fiber.Ctx) error {
	id := c.Params("id")

	var req struct {
		Title   *string  `json:"title"`
		Content *string  `json:"content"`
		Tags    []string `json:"tags"`
	}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}

	// TODO: Fetch existing document
	// TODO: Check user has write access
	// TODO: Create new version
	// TODO: Update document

	return c.JSON(fiber.Map{
		"id":         id,
		"title":      req.Title,
		"content":    req.Content,
		"tags":       req.Tags,
		"updated_at": time.Now().Format(time.RFC3339),
		"message":    "Document updated successfully",
	})
}

// DeleteDocument soft-deletes a document
func DeleteDocument(c *fiber.Ctx) error {
	id := c.Params("id")

	// TODO: Check user has delete access
	// TODO: Soft delete (set deleted_at)

	return c.JSON(fiber.Map{
		"id":      id,
		"deleted": true,
		"message": "Document deleted successfully",
	})
}
