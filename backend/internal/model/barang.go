package model

import "time"

// Barang adalah resource CRUD ke-2, punya relasi ke Kategori (belongs to).
// Relasi ini yang ditampilkan dengan Preload saat GET.
type Barang struct {
	ID         uint      `json:"id" gorm:"primaryKey"`
	Nama       string    `json:"nama" gorm:"size:150;not null"`
	KodeBarang string    `json:"kode_barang" gorm:"size:50;not null;uniqueIndex"`
	Stok       int       `json:"stok" gorm:"not null;default:0"`
	Kondisi    string    `json:"kondisi" gorm:"size:30;not null;default:baik"` // baik, rusak ringan, rusak berat
	KategoriID uint      `json:"kategori_id" gorm:"not null"`
	Kategori   *Kategori `json:"kategori,omitempty" gorm:"foreignKey:KategoriID"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}
