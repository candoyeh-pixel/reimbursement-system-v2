package api

import (
	"reimbursement-system/backend/internal/database"
	"reimbursement-system/backend/internal/models"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

func GetVendors(c *fiber.Ctx) error {
	var vendors []models.Vendor
	if err := database.DB.Find(&vendors).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to fetch vendors"})
	}
	return c.JSON(vendors)
}

func GetVendor(c *fiber.Ctx) error {
	id := c.Params("id")
	var vendor models.Vendor
	if err := database.DB.First(&vendor, "id = ?", id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return c.Status(404).JSON(fiber.Map{"error": "Vendor not found"})
		}
		return c.Status(500).JSON(fiber.Map{"error": "Database error"})
	}
	return c.JSON(vendor)
}

func CreateVendor(c *fiber.Ctx) error {
	var vendor models.Vendor
	if err := c.BodyParser(&vendor); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}
	vendor.ID = uuid.New().String()
	vendor.CreatedAt = time.Now()
	vendor.UpdatedAt = time.Now()
	if err := database.DB.Create(&vendor).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to create vendor"})
	}
	return c.Status(201).JSON(vendor)
}

func UpdateVendor(c *fiber.Ctx) error {
	id := c.Params("id")
	var vendor models.Vendor
	if err := database.DB.First(&vendor, "id = ?", id).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Vendor not found"})
	}
	if err := c.BodyParser(&vendor); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}
	vendor.UpdatedAt = time.Now()
	if err := database.DB.Save(&vendor).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to update vendor"})
	}
	return c.JSON(vendor)
}

func CreateVendorRequest(c *fiber.Ctx) error {
	var req models.VendorRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}

	req.ID = uuid.New().String()
	req.Status = "pending"
	req.Timestamp = time.Now()

	if err := database.DB.Create(&req).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to create vendor request"})
	}

	return c.Status(201).JSON(req)
}

func GetVendorRequests(c *fiber.Ctx) error {
	var requests []models.VendorRequest
	if err := database.DB.Order("timestamp desc").Find(&requests).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to fetch vendor requests"})
	}
	return c.JSON(requests)
}
