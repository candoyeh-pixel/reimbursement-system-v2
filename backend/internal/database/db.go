package database

import (
	"log"

	"reimbursement-system/backend/internal/auth"
	"reimbursement-system/backend/internal/models"

	"github.com/google/uuid"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func InitDB() {
	log.Printf("Connecting to local SQLite database...")
	var err error
	DB, err = gorm.Open(sqlite.Open("reimbursement.db"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})

	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	log.Println("Database connected successfully")

	// Run migrations
	err = DB.AutoMigrate(
		&models.User{},
		&models.Vendor{},
		&models.Claim{},
		&models.ClaimItem{},
		&models.ClaimHistory{},
		&models.VendorRequest{},
		&models.Payment{},
		&models.PaymentDetails{},
		&models.ServiceDetails{},
	)

	if err != nil {
		log.Fatal("Failed to run migrations:", err)
	}

	log.Println("Database migrated successfully")

	SeedUsers()
}

func SeedUsers() {
	var count int64
	DB.Model(&models.User{}).Count(&count)
	if count == 0 {
		passwordHash, _ := auth.HashPassword("admin123")
		email := "admin@example.com"
		admin := models.User{
			ID:           uuid.New().String(),
			Name:         "Admin",
			Email:        &email,
			PasswordHash: passwordHash,
			RoleName:     "admin",
			Permissions:  "admin,finance_audit",
		}
		DB.Create(&admin)
		log.Println("Test user created: admin@example.com / admin123")
	}
}
