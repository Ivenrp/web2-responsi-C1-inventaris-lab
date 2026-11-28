package model

import "time"

// Barang merepresentasikan item/alat inventaris di laboratorium.
// Resource CRUD ke-2 (dikerjakan oleh Alfian), punya relasi belongs-to
// ke Kategori yang ditampilkan dengan Preload saat query GET.
type Barang struct {
	ID         uint      `json:"id" gorm:"primaryKey"`
	Nama       string    `json:"nama" gorm:"size:150;not null"`
	KodeBarang string    `json:"kode_barang" gorm:"size:50;not null;uniqueIndex"`
	Stok       int       `json:"stok" gorm:"not null;default:0"`
	Kondisi    string    `json:"kondisi" gorm:"size:30;not null;default:baik"` // baik, rusak ringan, rusak berat
	KategoriID uint      `json:"kategori_id" gorm:"not null;index"`           // index untuk mempercepat query JOIN & filter
	Kategori   *Kategori `json:"kategori,omitempty" gorm:"foreignKey:KategoriID"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}
