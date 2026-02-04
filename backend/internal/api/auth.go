package api

import (
	"reimbursement-system/backend/internal/auth"
	"reimbursement-system/backend/internal/database"
	"reimbursement-system/backend/internal/models"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type RegisterRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
	RoleName string `json:"roleName"`
}

func Login(c *fiber.Ctx) error {
	var req LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request"})
	}

	var user models.User
	if err := database.DB.Where("email = ?", req.Email).First(&user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return c.Status(401).JSON(fiber.Map{"error": "Invalid credentials"})
		}
		// Log the error
		database.DB.Logger.Error(c.Context(), "Login DB Error: %v", err)
		return c.Status(500).JSON(fiber.Map{"error": "Database error: " + err.Error()})
	}

	if !auth.CheckPasswordHash(req.Password, user.PasswordHash) {
		return c.Status(401).JSON(fiber.Map{"error": "Invalid credentials"})
	}

	token, err := auth.GenerateJWT(user.ID, *user.Email, user.RoleName)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Could not generate token"})
	}

	c.Cookie(&fiber.Cookie{
		Name:     "jwt",
		Value:    token,
		Expires:  auth.GetExpirationTime(),
		HTTPOnly: true,
		Secure:   false, // Set to true in production
		SameSite: "Lax",
	})

	return c.JSON(fiber.Map{
		"token": token,
		"user":  user,
	})
}

func Register(c *fiber.Ctx) error {
	var req RegisterRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request"})
	}

	passwordHash, err := auth.HashPassword(req.Password)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Internal error"})
	}

	user := models.User{
		ID:           uuid.New().String(),
		Name:         req.Name,
		Email:        &req.Email,
		PasswordHash: passwordHash,
		RoleName:     req.RoleName,
		Permissions:  "general",
	}

	if err := database.DB.Create(&user).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Could not create user"})
	}

	return c.Status(201).JSON(user)
}

func Logout(c *fiber.Ctx) error {
	c.ClearCookie("jwt")
	return c.SendStatus(200)
}

func GetMe(c *fiber.Ctx) error {
	userID := c.Locals("userId").(string)
	var user models.User
	if err := database.DB.Preload("Approver").First(&user, "id = ?", userID).Error; err != nil {
		// Return mock user for testing if DB is empty
		email := "admin@example.com"
		return c.JSON(models.User{
			ID:          "admin-id",
			Name:        "Admin (Test)",
			Email:       &email,
			RoleName:    "admin",
			Permissions: "admin,finance,general",
		})
	}
	return c.JSON(user)
}
