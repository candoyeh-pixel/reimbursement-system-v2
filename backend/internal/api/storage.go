package api

import (
	"reimbursement-system/backend/internal/storage"

	"github.com/gofiber/fiber/v2"
)

var FileStorage storage.StorageService

func InitStorage(baseDir string) {
	FileStorage = storage.NewLocalStorage(baseDir)
}

func UploadFile(c *fiber.Ctx) error {
	path, err := FileStorage.SaveFile(c, "file")
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to upload file"})
	}

	return c.JSON(fiber.Map{
		"path": path,
		"url":  "/uploads/" + path, // This assumes the app serves /uploads
	})
}
