package router

import (
	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"

	"inventaris-lab/internal/config"
	"inventaris-lab/internal/handler"
	"inventaris-lab/internal/middleware"
	"inventaris-lab/internal/model"
)

// Setup mendaftarkan seluruh route aplikasi.
func Setup(app *fiber.App, db *gorm.DB, cfg *config.Config) {
	authHandler := handler.NewAuthHandler(db, cfg)
	kategoriHandler := handler.NewKategoriHandler(db)
	barangHandler := handler.NewBarangHandler(db)
	peminjamanHandler := handler.NewPeminjamanHandler(db)

	authRequired := middleware.AuthRequired(cfg.JWTSecret)
	adminOnly := middleware.HanyaPeran(model.RoleAdmin)

	api := app.Group("/api")

	api.Get("/status", handler.Status)

	// ---- Auth ----
	auth := api.Group("/auth")
	auth.Post("/register", authHandler.Register)
	auth.Post("/login", authHandler.Login)
	auth.Get("/profile", authHandler.Profile, authRequired)
	auth.Post("/logout", authHandler.Logout, authRequired)

	// ---- Kategori ----
	// Read: siapa saja yang login boleh lihat. Write: admin only.
	kategori := api.Group("/kategori")
	kategori.Get("/", kategoriHandler.GetAll, authRequired)
	kategori.Get("/:id", kategoriHandler.GetByID, authRequired)
	kategori.Post("/", kategoriHandler.Create, authRequired, adminOnly)
	kategori.Put("/:id", kategoriHandler.Update, authRequired, adminOnly)
	kategori.Delete("/:id", kategoriHandler.Delete, authRequired, adminOnly)

	// ---- Barang ----
	barang := api.Group("/barang")
	barang.Get("/", barangHandler.GetAll, authRequired)
	barang.Get("/:id", barangHandler.GetByID, authRequired)
	barang.Post("/", barangHandler.Create, authRequired, adminOnly)
	barang.Put("/:id", barangHandler.Update, authRequired, adminOnly)
	// Fiber v3 meminta endpoint sebagai argumen pertama, lalu middleware.
	barang.Delete("/:id", barangHandler.Delete, authRequired, adminOnly)

	// ---- Peminjaman ----
	peminjaman := api.Group("/peminjaman")
	peminjaman.Get("/", peminjamanHandler.GetAll, authRequired)
	peminjaman.Get("/:id", peminjamanHandler.GetByID, authRequired)
	peminjaman.Post("/", peminjamanHandler.Create, authRequired) // semua role login boleh mengajukan
	peminjaman.Put("/:id/status", peminjamanHandler.UpdateStatus, authRequired, adminOnly)
	peminjaman.Delete("/:id", peminjamanHandler.Delete, authRequired) // cek kepemilikan di dalam handler
}
