package api

import (
	"reimbursement-system/backend/internal/database"
	"reimbursement-system/backend/internal/models"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

func GetClaims(c *fiber.Ctx) error {
	userID := c.Locals("userId").(string)
	role := c.Locals("role").(string)

	status := c.Query("status")
	applicantID := c.Query("applicantId")
	claimType := c.Query("type")
	payee := c.Query("payee")

	var claims []models.Claim
	db := database.DB.Preload("Applicant").Preload("Vendor")

	if role != "admin" && role != "財務" {
		if applicantID == "" {
			applicantID = userID
		}
	}

	if applicantID != "" {
		db = db.Where("applicant_id = ?", applicantID)
	}

	if status != "" {
		db = db.Where("status = ?", status)
	}

	if claimType != "" {
		db = db.Where("type = ?", claimType)
	}

	if payee != "" {
		db = db.Where("payee LIKE ?", "%"+payee+"%")
	}

	if err := db.Order("created_at desc").Find(&claims).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to fetch claims"})
	}

	return c.JSON(claims)
}

func GetClaim(c *fiber.Ctx) error {
	id := c.Params("id")
	var claim models.Claim
	if err := database.DB.Preload("Applicant").Preload("Vendor").Preload("LineItems").Preload("History").Preload("PaymentDetails").Preload("ServiceDetails").First(&claim, "id = ?", id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return c.Status(404).JSON(fiber.Map{"error": "Claim not found"})
		}
		return c.Status(500).JSON(fiber.Map{"error": "Database error"})
	}

	return c.JSON(claim)
}

func CreateClaim(c *fiber.Ctx) error {
	userID := c.Locals("userId").(string)
	var claim models.Claim
	if err := c.BodyParser(&claim); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}

	claim.ID = uuid.New().String()
	claim.ApplicantID = userID
	claim.CreatedAt = time.Now()
	claim.UpdatedAt = time.Now()
	if claim.Date.IsZero() {
		claim.Date = time.Now()
	}

	// Assign IDs to line items
	for i := range claim.LineItems {
		claim.LineItems[i].ID = uuid.New().String()
		claim.LineItems[i].ClaimID = claim.ID
		claim.LineItems[i].CreatedAt = time.Now()
		claim.LineItems[i].UpdatedAt = time.Now()
	}

	claim.History = []models.ClaimHistory{
		{
			ID:        uuid.New().String(),
			ClaimID:   claim.ID,
			Timestamp: time.Now(),
			ActorID:   userID,
			ActorName: "System",
			Action:    "submitted",
		},
	}

	if err := database.DB.Create(&claim).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to create claim"})
	}

	return c.Status(201).JSON(claim)
}

func UpdateClaim(c *fiber.Ctx) error {
	id := c.Params("id")
	var claim models.Claim
	if err := database.DB.First(&claim, "id = ?", id).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Claim not found"})
	}

	var updates models.Claim
	if err := c.BodyParser(&updates); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}

	updates.UpdatedAt = time.Now()
	if err := database.DB.Model(&claim).Updates(updates).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to update claim"})
	}

	return c.JSON(claim)
}

func UpdateClaimStatus(c *fiber.Ctx) error {
	id := c.Params("id")
	userID := c.Locals("userId").(string)

	var req struct {
		Status string `json:"status"`
		Note   string `json:"note"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}

	var claim models.Claim
	if err := database.DB.First(&claim, "id = ?", id).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Claim not found"})
	}

	claim.Status = models.ClaimStatus(req.Status)
	claim.UpdatedAt = time.Now()

	history := models.ClaimHistory{
		ID:        uuid.New().String(),
		ClaimID:   id,
		Timestamp: time.Now(),
		ActorID:   userID,
		ActorName: "System",
		Action:    "status_change",
		Note:      &req.Note,
	}

	err := database.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Save(&claim).Error; err != nil {
			return err
		}
		if err := tx.Create(&history).Error; err != nil {
			return err
		}
		return nil
	})

	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to update status"})
	}

	return c.JSON(claim)
}

func DeleteClaim(c *fiber.Ctx) error {
	id := c.Params("id")
	if err := database.DB.Delete(&models.Claim{}, "id = ?", id).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to delete claim"})
	}
	return c.SendStatus(204)
}

func GetDashboardStats(c *fiber.Ctx) error {
	userID := c.Locals("userId").(string)

	var stats struct {
		Drafts      int64   `json:"drafts"`
		Pending     int64   `json:"pending"`
		Approved    int64   `json:"approved"`
		Rejected    int64   `json:"rejected"`
		TotalAmount float64 `json:"totalAmount"`
	}

	database.DB.Model(&models.Claim{}).Where("applicant_id = ? AND status = ?", userID, "draft").Count(&stats.Drafts)
	database.DB.Model(&models.Claim{}).Where("applicant_id = ? AND (status = ? OR status = ? OR status = ?)", userID, "pending_approval", "pending_finance", "pending_finance_review").Count(&stats.Pending)
	database.DB.Model(&models.Claim{}).Where("applicant_id = ? AND status = ?", userID, "approved").Count(&stats.Approved)
	database.DB.Model(&models.Claim{}).Where("applicant_id = ? AND status = ?", userID, "rejected").Count(&stats.Rejected)
	database.DB.Model(&models.Claim{}).Where("applicant_id = ?", userID).Select("sum(amount)").Scan(&stats.TotalAmount)

	return c.JSON(stats)
}
