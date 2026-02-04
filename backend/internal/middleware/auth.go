package middleware

import (
	"github.com/gofiber/fiber/v2"
)

func AuthRequired(c *fiber.Ctx) error {
	// BYPASS AUTH FOR TESTING
	c.Locals("userId", "admin-id")
	c.Locals("email", "admin@example.com")
	c.Locals("role", "admin")
	return c.Next()
}

func FinanceOnly(c *fiber.Ctx) error {
	// BYPASS FINANCE CHECK FOR TESTING
	return c.Next()
}
