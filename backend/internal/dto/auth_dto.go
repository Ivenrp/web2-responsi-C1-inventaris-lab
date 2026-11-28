package dto

// RegisterRequest adalah body untuk POST /api/auth/register.
// Catatan: field Role sengaja TIDAK ADA di sini — registrasi publik tidak boleh
// bisa memilih role admin (sesuai ketentuan soal). Role admin dibuat manual lewat
// seeder/database langsung, bukan lewat endpoint publik.
type RegisterRequest struct {
	Nama     string `json:"nama" validate:"required,min=2,max=100"`
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=6"`
}

// LoginRequest adalah body untuk POST /api/auth/login.
type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

// AuthResponse dikembalikan setelah register/login berhasil.
type AuthResponse struct {
	Token string      `json:"token"`
	User  interface{} `json:"user"`
}
