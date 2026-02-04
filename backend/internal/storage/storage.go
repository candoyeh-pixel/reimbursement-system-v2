package storage

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/gofiber/fiber/v2"
)

type StorageService interface {
	SaveFile(file *fiber.Ctx, formKey string) (string, error)
	DeleteFile(path string) error
}

type LocalStorage struct {
	BaseDir string
}

func NewLocalStorage(baseDir string) *LocalStorage {
	if _, err := os.Stat(baseDir); os.IsNotExist(err) {
		os.MkdirAll(baseDir, 0755)
	}
	return &LocalStorage{BaseDir: baseDir}
}

func (s *LocalStorage) SaveFile(c *fiber.Ctx, formKey string) (string, error) {
	file, err := c.FormFile(formKey)
	if err != nil {
		return "", err
	}

	// Create date-based folder: uploads/YYYYMM/
	yearMonth := time.Now().Format("200601")
	dirPath := filepath.Join(s.BaseDir, yearMonth)
	if _, err := os.Stat(dirPath); os.IsNotExist(err) {
		os.MkdirAll(dirPath, 0755)
	}

	// Generate unique filename
	fileName := fmt.Sprintf("%d-%s", time.Now().UnixNano(), file.Filename)
	savePath := filepath.Join(dirPath, fileName)

	if err := c.SaveFile(file, savePath); err != nil {
		return "", err
	}

	// Return relative path for URL generation
	return filepath.Join(yearMonth, fileName), nil
}

func (s *LocalStorage) DeleteFile(path string) error {
	fullPath := filepath.Join(s.BaseDir, path)
	return os.Remove(fullPath)
}
