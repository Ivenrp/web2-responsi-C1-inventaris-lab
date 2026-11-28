package config

import (
	"fmt"
	"log"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"inventaris-lab/internal/model"
)

// ConnectDB membuka koneksi ke MySQL/MariaDB menggunakan GORM.
func ConnectDB(cfg *Config) *gorm.DB {
	dsn := fmt.Sprintf(
		"%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		cfg.DBUser, cfg.DBPassword, cfg.DBHost, cfg.DBPort, cfg.DBName,
	)

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	})
	if err != nil {
		log.Fatalf("Gagal konek ke database: %v", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("Gagal mengambil koneksi SQL mentah: %v", err)
	}
	sqlDB.SetMaxOpenConns(10)
	sqlDB.SetMaxIdleConns(5)
	sqlDB.SetConnMaxLifetime(time.Hour)

	log.Println("Berhasil konek ke database:", cfg.DBName)
	return db
}

// Migrate menjalankan auto-migration untuk semua model.
// Dipanggil sekali saat aplikasi start.
func Migrate(db *gorm.DB) {
	err := db.AutoMigrate(
		&model.User{},
		&model.Kategori{},
		&model.Barang{},
		&model.Peminjaman{},
	)
	if err != nil {
		log.Fatalf("Migrasi database gagal: %v", err)
	}
	log.Println("Migrasi database berhasil")
}
