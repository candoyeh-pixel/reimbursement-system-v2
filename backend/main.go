package main

import (
	"log"
	"os"

	"reimbursement-system/backend/internal/api"
	"reimbursement-system/backend/internal/database"
	"reimbursement-system/backend/internal/middleware"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/joho/godotenv"
)

func main() {
	// Load root .env
	err := godotenv.Load("../.env")
	if err != nil {
		log.Println("Note: Error loading .env file from root, checking local")
		godotenv.Load()
	}

	// Initialize DB
	database.InitDB()

	// Initialize Storage
	api.InitStorage("./uploads")

	app := fiber.New(fiber.Config{
		ReadBufferSize:  32768,
		WriteBufferSize: 32768,
	})

	// Middleware
	app.Use(logger.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins:     "http://localhost:5173", // Standard SvelteKit dev port
		AllowHeaders:     "Origin, Content-Type, Accept, Authorization",
		AllowMethods:     "GET,POST,HEAD,PUT,DELETE,PATCH",
		AllowCredentials: true,
	}))

	// Public Routes
	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendString("Reimbursement System API is running")
	})

	auth := app.Group("/api/auth")
	auth.Post("/login", api.Login)
	auth.Post("/register", api.Register)
	auth.Post("/logout", api.Logout)

	// Protected Routes
	apiGroup := app.Group("/api", middleware.AuthRequired)
	apiGroup.Get("/me", api.GetMe)

	// Vendors
	apiGroup.Get("/vendors", api.GetVendors)
	apiGroup.Post("/vendors", api.CreateVendor)
	apiGroup.Patch("/vendors/:id", api.UpdateVendor)
	apiGroup.Get("/vendor-requests", api.GetVendorRequests)

	// Claims
	apiGroup.Get("/claims", api.GetClaims)
	apiGroup.Get("/claims/:id", api.GetClaim)
	apiGroup.Post("/claims", api.CreateClaim)
	apiGroup.Delete("/claims/:id", api.DeleteClaim)
	apiGroup.Patch("/claims/:id/status", api.UpdateClaimStatus)
	apiGroup.Get("/dashboard/stats", api.GetDashboardStats)

	// Storage
	apiGroup.Post("/upload", api.UploadFile)

	// Serve static files (uploads)
	app.Static("/uploads", "./uploads")

	port := os.Getenv("PORT")
	if port == "" {
		port = "3001"
	}

	log.Fatal(app.Listen(":" + port))
}
