package model

import "time"

// Kategori adalah salah satu dari 3 resource CRUD utama.
// Contoh: "Elektronik", "Alat Ukur", "Kaca & Gelas Lab".
type Kategori struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	Nama      string    `json:"nama" gorm:"size:100;not null;uniqueIndex"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
