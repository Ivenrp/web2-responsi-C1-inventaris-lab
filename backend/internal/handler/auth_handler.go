package handler

import (
	"strconv"

	"github.com/gofiber/fiber/v3"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"inventaris-lab/internal/config"
	"inventaris-lab/internal/dto"
	"inventaris-lab/internal/model"
	"inventaris-lab/internal/utils"
)

type AuthHandler struct {
	DB  *gorm.DB
	Cfg *config.Config
}

func NewAuthHandler(db *gorm.DB, cfg *config.Config) *AuthHandler {
	return &AuthHandler{DB: db, Cfg: cfg}
}

// Register -> POST /api/auth/register
func (h *AuthHandler) Register(c fiber.Ctx) error {
	var req dto.RegisterRequest
	if err := c.Bind().Body(&req); err != nil {
		return utils.Fail(c, fiber.StatusBadRequest, "Body request tidak valid", nil)
	}

	if errs := utils.ValidateStruct(req); errs != nil {
		return utils.Fail(c, fiber.StatusUnprocessableEntity, "Validasi gagal", errs)
	}

	// Cek email sudah dipakai atau belum
	var existing model.User
	if err := h.DB.Where("email = ?", req.Email).First(&existing).Error; err == nil {
		return utils.Fail(c, fiber.StatusUnprocessableEntity, "Validasi gagal", fiber.Map{
			"email": "email sudah terdaftar",
		})
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return utils.Fail(c, fiber.StatusInternalServerError, "Gagal memproses password", nil)
	}

	user := model.User{
		Nama:     req.Nama,
		Email:    req.Email,
		Password: string(hashed),
		Role:     model.RoleMahasiswa, // registrasi publik selalu jadi mahasiswa, admin dibuat manual
	}

	if err := h.DB.Create(&user).Error; err != nil {
		return utils.Fail(c, fiber.StatusInternalServerError, "Gagal membuat akun", nil)
	}

	expHours, _ := strconv.Atoi(h.Cfg.JWTExpHours)
	if expHours <= 0 {
		expHours = 24
	}
	token, err := utils.GenerateToken(user.ID, user.Role, h.Cfg.JWTSecret, expHours)
	if err != nil {
		return utils.Fail(c, fiber.StatusInternalServerError, "Gagal membuat token", nil)
	}

	return utils.Success(c, fiber.StatusCreated, "Registrasi berhasil", dto.AuthResponse{
		Token: token,
		User:  user,
	})
}

// Login -> POST /api/auth/login
func (h *AuthHandler) Login(c fiber.Ctx) error {
	var req dto.LoginRequest
	if err := c.Bind().Body(&req); err != nil {
		return utils.Fail(c, fiber.StatusBadRequest, "Body request tidak valid", nil)
	}

	if errs := utils.ValidateStruct(req); errs != nil {
		return utils.Fail(c, fiber.StatusUnprocessableEntity, "Validasi gagal", errs)
	}

	var user model.User
	if err := h.DB.Where("email = ?", req.Email).First(&user).Error; err != nil {
		return utils.Fail(c, fiber.StatusUnauthorized, "Email atau password salah", nil)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return utils.Fail(c, fiber.StatusUnauthorized, "Email atau password salah", nil)
	}

	expHours, _ := strconv.Atoi(h.Cfg.JWTExpHours)
	if expHours <= 0 {
		expHours = 24
	}
	token, err := utils.GenerateToken(user.ID, user.Role, h.Cfg.JWTSecret, expHours)
	if err != nil {
		return utils.Fail(c, fiber.StatusInternalServerError, "Gagal membuat token", nil)
	}

	return utils.Success(c, fiber.StatusOK, "Login berhasil", dto.AuthResponse{
		Token: token,
		User:  user,
	})
}

// Profile -> GET /api/auth/profile (butuh login)
func (h *AuthHandler) Profile(c fiber.Ctx) error {
	userID := c.Locals("user_id").(uint)

	var user model.User
	if err := h.DB.First(&user, userID).Error; err != nil {
		return utils.Fail(c, fiber.StatusNotFound, "User tidak ditemukan", nil)
	}

	return utils.Success(c, fiber.StatusOK, "Berhasil mengambil profil", user)
}

// Logout -> POST /api/auth/logout (butuh login)
// Sesuai ketentuan soal: minimal token dihapus di sisi frontend (stateless JWT).
// Endpoint ini sekadar konfirmasi agar frontend punya titik tetap untuk clear token + redirect.
func (h *AuthHandler) Logout(c fiber.Ctx) error {
	return utils.Success(c, fiber.StatusOK, "Logout berhasil, hapus token di client", nil)
}
