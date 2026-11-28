package model

import "time"

// Status peminjaman.
const (
	StatusDiajukan     = "diajukan"
	StatusDisetujui    = "disetujui"
	StatusDitolak      = "ditolak"
	StatusDikembalikan = "dikembalikan"
)

// Peminjaman adalah resource CRUD ke-3, punya relasi ke Barang dan User.
// Endpoint daftar peminjaman punya pagination + filter status (lihat handler).
type Peminjaman struct {
	ID             uint       `json:"id" gorm:"primaryKey"`
	BarangID       uint       `json:"barang_id" gorm:"not null"`
	Barang         *Barang    `json:"barang,omitempty" gorm:"foreignKey:BarangID"`
	UserID         uint       `json:"user_id" gorm:"not null"`
	User           *User      `json:"user,omitempty" gorm:"foreignKey:UserID"`
	Jumlah         int        `json:"jumlah" gorm:"not null;default:1"`
	Keperluan      string     `json:"keperluan" gorm:"size:255"`
	TanggalPinjam  time.Time  `json:"tanggal_pinjam"`
	TanggalKembali *time.Time `json:"tanggal_kembali"`
	Status         string     `json:"status" gorm:"size:20;not null;default:diajukan"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}
