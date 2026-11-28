package main

import (
	"errors"
	"log"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/logger"
	"github.com/gofiber/fiber/v3/middleware/recover"

	"inventaris-lab/internal/config"
	"inventaris-lab/internal/router"
	"inventaris-lab/internal/utils"
)

func main() {
	cfg := config.Load()

	if cfg.JWTSecret == "" {
		log.Fatal("JWT_SECRET belum di-set di environment variable. Isi JWT_SECRET dengan string acak yang panjang.")
	}

	db := config.ConnectDB(cfg)
	config.Migrate(db)

	app := fiber.New(fiber.Config{
		ErrorHandler: globalErrorHandler,
	})

	// Middleware global (wajib sesuai ketentuan soal: recover, logger, CORS)
	app.Use(recover.New())
	app.Use(logger.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: splitOrigins(cfg.FrontendURL),
		AllowHeaders: []string{"Origin", "Content-Type", "Accept", "Authorization"},
		AllowMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
	}))

	router.Setup(app, db, cfg)

	log.Printf("Server berjalan di port %s", cfg.AppPort)
	log.Fatal(app.Listen(":" + cfg.AppPort))
}

// globalErrorHandler memastikan detail error internal tidak pernah bocor ke klien,
// dan tetap membalas dalam format Response yang konsisten.
func globalErrorHandler(c fiber.Ctx, err error) error {
	code := fiber.StatusInternalServerError
	var fe *fiber.Error
	if errors.As(err, &fe) {
		code = fe.Code
	}

	log.Printf("Error: %v", err)

	message := "Terjadi kesalahan pada server"
	if code == fiber.StatusNotFound {
		message = "Rute tidak ditemukan"
	}

	return utils.Fail(c, code, message, nil)
}

// splitOrigins mengizinkan FRONTEND_URL berisi beberapa origin dipisah koma.
func splitOrigins(raw string) []string {
	var out []string
	for _, o := range strings.Split(raw, ",") {
		if o = strings.TrimRight(strings.TrimSpace(o), "/"); o != "" {
			out = append(out, o)
		}
	}
	return out
}
