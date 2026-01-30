package handlers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

// ===== Request/Response Types =====

type RegisterRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Name     string `json:"name"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type AuthResponse struct {
	Token string      `json:"token"`
	User  interface{} `json:"user"`
}

// ===== Auth Handlers =====

// Register creates a new user account
func Register(c *fiber.Ctx) error {
	var req RegisterRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}

	// Validate
	if req.Email == "" || req.Password == "" {
		return c.Status(400).JSON(fiber.Map{"error": "Email and password are required"})
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to hash password"})
	}

	// TODO: Save to database
	user := fiber.Map{
		"id":    uuid.New().String(),
		"email": req.Email,
		"name":  req.Name,
	}
	_ = hashedPassword // Will be used when DB is connected

	// TODO: Generate JWT token
	token := "mock-jwt-token"

	return c.Status(201).JSON(AuthResponse{
		Token: token,
		User:  user,
	})
}

// Login authenticates a user
func Login(c *fiber.Ctx) error {
	var req LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}

	// TODO: Fetch user from database
	// TODO: Verify password with bcrypt.CompareHashAndPassword
	// TODO: Generate JWT token

	// Mock response for now
	return c.JSON(AuthResponse{
		Token: "mock-jwt-token",
		User: fiber.Map{
			"id":    uuid.New().String(),
			"email": req.Email,
		},
	})
}
