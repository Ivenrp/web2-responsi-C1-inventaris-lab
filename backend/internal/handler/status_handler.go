package handler

import (
	"github.com/gofiber/fiber/v3"

	"inventaris-lab/internal/utils"
)

// Status -> GET /api/status
// Dipakai untuk cek apakah API sudah online (lihat checklist deployment di soal).
func Status(c fiber.Ctx) error {
	return utils.Success(c, fiber.StatusOK, "API Inventaris Laboratorium berjalan normal", fiber.Map{
		"status": "ok",
	})
}
