package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

// Config menampung semua konfigurasi aplikasi yang dibaca dari environment variable.
type Config struct {
	AppPort     string
	DBHost      string
	DBPort      string
	DBUser      string
	DBPassword  string
	DBName      string
	JWTSecret   string
	JWTExpHours string
	FrontendURL string
}

// Load membaca file .env (jika ada) lalu mengambil nilai dari environment variable.
// Di production (hosting), .env biasanya tidak ada dan env var di-set langsung oleh platform.
func Load() *Config {
	if err := godotenv.Load(); err != nil {
		log.Println("Info: file .env tidak ditemukan, membaca langsung dari environment variable")
	}

	// Sebagian hosting (Railway, Render, dll) memberi env var PORT, bukan APP_PORT.
	port := getEnv("PORT", getEnv("APP_PORT", "3000"))

	return &Config{
		AppPort:     port,
		DBHost:      getEnv("DB_HOST", "127.0.0.1"),
		DBPort:      getEnv("DB_PORT", "3306"),
		DBUser:      getEnv("DB_USER", "root"),
		DBPassword:  getEnv("DB_PASSWORD", ""),
		DBName:      getEnv("DB_NAME", "inventaris_lab"),
		JWTSecret:   getEnv("JWT_SECRET", ""),
		JWTExpHours: getEnv("JWT_EXP_HOURS", "24"),
		FrontendURL: getEnv("FRONTEND_URL", "http://localhost:5500"),
	}
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok && value != "" {
		return value
	}
	return fallback
}
