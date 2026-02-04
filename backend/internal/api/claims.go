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

	// Filtering logic based on role
	if role != "admin" && role != "財務" && role != "finance" {
		if applicantID == "" {
			applicantID = userID
		}
	}

	if applicantID != "" {
		db = db.Where("applicant_id = ?", applicantID)
	}

	if status != "" {
		// Handle "pending" query as the collection of all non-final, non-draft states
		if status == "pending" {
			db = db.Where("status IN ?", []string{
				string(models.ClaimStatusPendingManager),
				string(models.ClaimStatusPendingFinance),
				string(models.ClaimStatusPendingPayment),
				string(models.ClaimStatusPendingReceipt),
				string(models.ClaimStatusPendingFinanceReview),
			})
		} else {
			db = db.Where("status = ?", status)
		}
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
		return c.Status(404).JSON(fiber.Map{"error": "Claim not found"})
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

	// Always start as draft or pending_manager unless status provided
	if claim.Status == "" {
		claim.Status = models.ClaimStatusPendingManager
	}

	err := database.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&claim).Error; err != nil {
			return err
		}

		if claim.PaymentDetails != nil {
			claim.PaymentDetails.ID = uuid.New().String()
			claim.PaymentDetails.ClaimID = claim.ID
			if err := tx.Create(claim.PaymentDetails).Error; err != nil {
				return err
			}
		}

		if claim.ServiceDetails != nil {
			claim.ServiceDetails.ID = uuid.New().String()
			claim.ServiceDetails.ClaimID = claim.ID
			if err := tx.Create(claim.ServiceDetails).Error; err != nil {
				return err
			}
		}

		for i := range claim.LineItems {
			claim.LineItems[i].ID = uuid.New().String()
			claim.LineItems[i].ClaimID = claim.ID
			claim.LineItems[i].CreatedAt = time.Now()
			claim.LineItems[i].UpdatedAt = time.Now()
			if err := tx.Create(&claim.LineItems[i]).Error; err != nil {
				return err
			}
		}

		return nil
	})

	if err != nil {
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
	role := c.Locals("role").(string)

	var req struct {
		Status string `json:"status"`
		Note   string `json:"note"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}

	var claim models.Claim
	if err := database.DB.Preload("LineItems").First(&claim, "id = ?", id).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Claim not found"})
	}

	oldStatus := claim.Status
	newStatus := models.ClaimStatus(req.Status)

	// WORKFLOW VALIDATION
	allowed := false
	if role == "admin" || role == "finance" || role == "財務" {
		allowed = true // Finance/Admin can advance most states
	} else if userID == claim.ApplicantID {
		if oldStatus == models.ClaimStatusDraft && newStatus == models.ClaimStatusPendingManager {
			allowed = true
		}
		if oldStatus == models.ClaimStatusPendingReceipt && newStatus == models.ClaimStatusPendingFinanceReview {
			allowed = true
		}
	} else {
		// Manager logic (simplified for now)
		if oldStatus == models.ClaimStatusPendingManager && (newStatus == models.ClaimStatusPendingFinance || newStatus == models.ClaimStatusRejected) {
			allowed = true
		}
	}

	if !allowed && role != "admin" {
		return c.Status(403).JSON(fiber.Map{"error": "Unauthorized status transition"})
	}

	// Automatic logic for payment: if moving to Payment -> Completed, check for receipts
	if oldStatus == models.ClaimStatusPendingPayment && newStatus == models.ClaimStatusCompleted {
		hasMissingReceipt := false
		if claim.Type == models.ClaimTypeEmployee {
			for _, item := range claim.LineItems {
				if !item.NoReceipt && (item.FileURL == nil || *item.FileURL == "") {
					hasMissingReceipt = true
					break
				}
			}
		}
		if hasMissingReceipt {
			newStatus = models.ClaimStatusPendingReceipt
		}
	}

	claim.Status = newStatus
	claim.UpdatedAt = time.Now()

	history := models.ClaimHistory{
		ID:        uuid.New().String(),
		ClaimID:   id,
		Timestamp: time.Now(),
		ActorID:   userID,
		ActorName: role,
		Action:    string(newStatus),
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
	userID := c.Locals("userId").(string)
	role := c.Locals("role").(string)

	var claim models.Claim
	if err := database.DB.First(&claim, "id = ?", id).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Claim not found"})
	}

	// Security check: Only applicant or admin can delete
	if role != "admin" && claim.ApplicantID != userID {
		return c.Status(403).JSON(fiber.Map{"error": "Unauthorized to delete this claim"})
	}

	// Status check: Only drafts or rejected claims can be deleted
	if claim.Status != models.ClaimStatusDraft && claim.Status != models.ClaimStatusRejected {
		return c.Status(400).JSON(fiber.Map{"error": "Only drafts or rejected claims can be deleted"})
	}

	// Transaction to delete claim and related items
	err := database.DB.Transaction(func(tx *gorm.DB) error {
		// Delete related items (History, LineItems, etc.)
		if err := tx.Where("claim_id = ?", id).Delete(&models.ClaimHistory{}).Error; err != nil {
			return err
		}
		if err := tx.Where("claim_id = ?", id).Delete(&models.ClaimItem{}).Error; err != nil {
			return err
		}
		if err := tx.Where("claim_id = ?", id).Delete(&models.PaymentDetails{}).Error; err != nil {
			return err
		}
		if err := tx.Where("claim_id = ?", id).Delete(&models.ServiceDetails{}).Error; err != nil {
			return err
		}
		if err := tx.Delete(&models.Claim{}, "id = ?", id).Error; err != nil {
			return err
		}
		return nil
	})

	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to delete claim and its dependencies"})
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

	database.DB.Model(&models.Claim{}).Where("applicant_id = ? AND status = ?", userID, models.ClaimStatusDraft).Count(&stats.Drafts)

	database.DB.Model(&models.Claim{}).Where("applicant_id = ? AND status IN ?", userID, []string{
		string(models.ClaimStatusPendingManager),
		string(models.ClaimStatusPendingFinance),
		string(models.ClaimStatusPendingPayment),
		string(models.ClaimStatusPendingReceipt),
		string(models.ClaimStatusPendingFinanceReview),
	}).Count(&stats.Pending)

	database.DB.Model(&models.Claim{}).Where("applicant_id = ? AND status = ?", userID, models.ClaimStatusCompleted).Count(&stats.Approved)
	database.DB.Model(&models.Claim{}).Where("applicant_id = ? AND status = ?", userID, models.ClaimStatusRejected).Count(&stats.Rejected)

	database.DB.Model(&models.Claim{}).Where("applicant_id = ?", userID).Select("COALESCE(sum(amount), 0)").Scan(&stats.TotalAmount)

	return c.JSON(stats)
}
