package handlers

import (
	"github.com/gofiber/fiber/v2"
)

// ===== AI Handlers =====

// AIChatRequest represents a chat request to the AI
type AIChatRequest struct {
	Messages []ChatMessage `json:"messages"`
	DocIDs   []string      `json:"doc_ids"` // Optional: context documents for RAG
	Model    string        `json:"model"`   // Optional: override default model
}

type ChatMessage struct {
	Role    string `json:"role"` // system, user, assistant
	Content string `json:"content"`
}

// AIChat handles chat requests with optional RAG context
func AIChat(c *fiber.Ctx) error {
	var req AIChatRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}

	if len(req.Messages) == 0 {
		return c.Status(400).JSON(fiber.Map{"error": "Messages are required"})
	}

	// TODO: Get org's AI settings (provider, API key, model)
	// TODO: If doc_ids provided, fetch documents and create embeddings for RAG
	// TODO: Build prompt with context
	// TODO: Call AI provider

	// Mock response
	response := fiber.Map{
		"message": fiber.Map{
			"role":    "assistant",
			"content": "This is a mock AI response. When the AI provider is configured, I'll be able to:\n\n1. **Answer questions** about your documents\n2. **Generate new documentation** based on your requirements\n3. **Research topics** and compile information\n4. **Update existing docs** with new information\n\nTo get started, configure your AI provider in Settings → AI Configuration.",
		},
		"usage": fiber.Map{
			"prompt_tokens":     100,
			"completion_tokens": 50,
			"total_tokens":      150,
		},
	}

	return c.JSON(response)
}

// Future AI endpoints:

// AIGenerate generates a document based on a prompt
// func AIGenerate(c *fiber.Ctx) error { ... }

// AIResearch performs web research and summarizes findings
// func AIResearch(c *fiber.Ctx) error { ... }

// AIEmbed creates embeddings for a document
// func AIEmbed(c *fiber.Ctx) error { ... }

// AISuggest suggests improvements for a document
// func AISuggest(c *fiber.Ctx) error { ... }
