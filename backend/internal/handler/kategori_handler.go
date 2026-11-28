package handler

import (
	"strconv"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"

	"inventaris-lab/internal/dto"
	"inventaris-lab/internal/model"
	"inventaris-lab/internal/utils"
)

type KategoriHandler struct {
	DB *gorm.DB
}

func NewKategoriHandler(db *gorm.DB) *KategoriHandler {
	return &KategoriHandler{DB: db}
}

// GetAll -> GET /api/kategori
func (h *KategoriHandler) GetAll(c fiber.Ctx) error {
	var kategoris []model.Kategori
	if err := h.DB.Order("nama asc").Find(&kategoris).Error; err != nil {
		return utils.Fail(c, fiber.StatusInternalServerError, "Gagal mengambil data kategori", nil)
	}
	return utils.Success(c, fiber.StatusOK, "Berhasil mengambil data kategori", kategoris)
}

// GetByID -> GET /api/kategori/:id
func (h *KategoriHandler) GetByID(c fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return utils.Fail(c, fiber.StatusBadRequest, "ID tidak valid", nil)
	}

	var kategori model.Kategori
	if err := h.DB.First(&kategori, id).Error; err != nil {
		return utils.Fail(c, fiber.StatusNotFound, "Kategori tidak ditemukan", nil)
	}
	return utils.Success(c, fiber.StatusOK, "Berhasil mengambil kategori", kategori)
}

// Create -> POST /api/kategori (admin only)
func (h *KategoriHandler) Create(c fiber.Ctx) error {
	var req dto.KategoriRequest
	if err := c.Bind().Body(&req); err != nil {
		return utils.Fail(c, fiber.StatusBadRequest, "Body request tidak valid", nil)
	}
	if errs := utils.ValidateStruct(req); errs != nil {
		return utils.Fail(c, fiber.StatusUnprocessableEntity, "Validasi gagal", errs)
	}

	kategori := model.Kategori{Nama: req.Nama}
	if err := h.DB.Create(&kategori).Error; err != nil {
		return utils.Fail(c, fiber.StatusInternalServerError, "Gagal membuat kategori", nil)
	}
	return utils.Success(c, fiber.StatusCreated, "Kategori berhasil dibuat", kategori)
}

// Update -> PUT /api/kategori/:id (admin only)
func (h *KategoriHandler) Update(c fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return utils.Fail(c, fiber.StatusBadRequest, "ID tidak valid", nil)
	}

	var kategori model.Kategori
	if err := h.DB.First(&kategori, id).Error; err != nil {
		return utils.Fail(c, fiber.StatusNotFound, "Kategori tidak ditemukan", nil)
	}

	var req dto.KategoriRequest
	if err := c.Bind().Body(&req); err != nil {
		return utils.Fail(c, fiber.StatusBadRequest, "Body request tidak valid", nil)
	}
	if errs := utils.ValidateStruct(req); errs != nil {
		return utils.Fail(c, fiber.StatusUnprocessableEntity, "Validasi gagal", errs)
	}

	kategori.Nama = req.Nama
	if err := h.DB.Save(&kategori).Error; err != nil {
		return utils.Fail(c, fiber.StatusInternalServerError, "Gagal memperbarui kategori", nil)
	}
	return utils.Success(c, fiber.StatusOK, "Kategori berhasil diperbarui", kategori)
}

// Delete -> DELETE /api/kategori/:id (admin only)
func (h *KategoriHandler) Delete(c fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return utils.Fail(c, fiber.StatusBadRequest, "ID tidak valid", nil)
	}

	var kategori model.Kategori
	if err := h.DB.First(&kategori, id).Error; err != nil {
		return utils.Fail(c, fiber.StatusNotFound, "Kategori tidak ditemukan", nil)
	}

	// Cegah hapus kategori yang masih dipakai barang
	var count int64
	h.DB.Model(&model.Barang{}).Where("kategori_id = ?", id).Count(&count)
	if count > 0 {
		return utils.Fail(c, fiber.StatusUnprocessableEntity, "Kategori masih dipakai oleh barang, tidak bisa dihapus", nil)
	}

	if err := h.DB.Delete(&kategori).Error; err != nil {
		return utils.Fail(c, fiber.StatusInternalServerError, "Gagal menghapus kategori", nil)
	}
	return utils.Success(c, fiber.StatusOK, "Kategori berhasil dihapus", nil)
}
