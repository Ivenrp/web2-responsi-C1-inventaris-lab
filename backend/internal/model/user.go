package model

import "time"

// Role yang tersedia di aplikasi. Hanya 2 role sesuai ketentuan tugas.
const (
	RoleAdmin     = "admin"     // bisa kelola kategori, barang, dan approve/reject peminjaman
	RoleMahasiswa = "mahasiswa" // bisa lihat barang & mengajukan peminjaman
)

// User merepresentasikan akun pengguna aplikasi.
type User struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	Nama      string    `json:"nama" gorm:"size:100;not null"`
	Email     string    `json:"email" gorm:"size:150;uniqueIndex;not null"`
	Password  string    `json:"-" gorm:"size:255;not null"` // "-" supaya tidak pernah ikut termuat di respons JSON
	Role      string    `json:"role" gorm:"size:20;not null;default:mahasiswa"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
