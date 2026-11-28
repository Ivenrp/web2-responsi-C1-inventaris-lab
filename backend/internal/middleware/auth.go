package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v3"

	"inventaris-lab/internal/utils"
)

// AuthRequired adalah middleware yang mengecek header "Authorization: Bearer <token>".
// Kalau valid, user_id dan role disimpan di c.Locals supaya bisa dipakai handler berikutnya.
// Pada Fiber v3, daftarkan handler endpoint lebih dulu, lalu middleware:
// route.Get("/", endpoint, AuthRequired(secret)).
func AuthRequired(jwtSecret string) fiber.Handler {
	return func(c fiber.Ctx) error {
		header := c.Get("Authorization")
		if header == "" || !strings.HasPrefix(header, "Bearer ") {
			return utils.Fail(c, fiber.StatusUnauthorized, "Token tidak ditemukan, silakan login", nil)
		}

		tokenString := strings.TrimPrefix(header, "Bearer ")
		claims, err := utils.ParseToken(tokenString, jwtSecret)
		if err != nil {
			return utils.Fail(c, fiber.StatusUnauthorized, "Token tidak valid atau sudah kedaluwarsa", nil)
		}

		c.Locals("user_id", claims.UserID)
		c.Locals("role", claims.Role)

		return c.Next()
	}
}

// HanyaPeran membatasi akses hanya untuk role tertentu.
// Pada Fiber v3, handler endpoint menjadi argumen pertama dan middleware
// mengikuti setelahnya. Urutan middleware tetap menentukan urutan pemeriksaan.
//
// Contoh BENAR:
//
//	barang.Delete("/:id", handler.HapusBarang,
//	    middleware.AuthRequired(secret), middleware.HanyaPeran("admin"))
func HanyaPeran(allowedRoles ...string) fiber.Handler {
	return func(c fiber.Ctx) error {
		role, ok := c.Locals("role").(string)
		if !ok {
			return utils.Fail(c, fiber.StatusUnauthorized, "Silakan login terlebih dahulu", nil)
		}

		for _, allowed := range allowedRoles {
			if role == allowed {
				return c.Next()
			}
		}

		return utils.Fail(c, fiber.StatusForbidden, "Anda tidak memiliki akses untuk aksi ini", nil)
	}
}
