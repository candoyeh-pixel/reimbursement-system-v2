package middleware

import (
	"reimbursement-system/backend/internal/auth"
	"strings"

	"github.com/gofiber/fiber/v2"
)

func AuthRequired(c *fiber.Ctx) error {
	var tokenString string

	// Check Cookie
	tokenString = c.Cookies("jwt")

	// Check Authorization header if cookie is missing
	if tokenString == "" {
		authHeader := c.Get("Authorization")
		if authHeader != "" && strings.HasPrefix(authHeader, "Bearer ") {
			tokenString = strings.TrimPrefix(authHeader, "Bearer ")
		}
	}

	if tokenString == "" {
		return c.Status(401).JSON(fiber.Map{"error": "Unauthorized"})
	}

	claims, err := auth.ValidateJWT(tokenString)
	if err != nil {
		return c.Status(401).JSON(fiber.Map{"error": "Invalid token"})
	}

	// Store claims in context
	c.Locals("userId", claims.UserID)
	c.Locals("email", claims.Email)
	c.Locals("role", claims.Role)

	return c.Next()
}

func FinanceOnly(c *fiber.Ctx) error {
	role := c.Locals("role").(string)
	if role != "財務" && role != "admin" {
		return c.Status(403).JSON(fiber.Map{"error": "Forbidden: Finance only"})
	}
	return c.Next()
}
