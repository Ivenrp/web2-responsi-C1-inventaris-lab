package handler

import (
	"math"
	"strconv"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"

	"inventaris-lab/internal/dto"
	"inventaris-lab/internal/model"
	"inventaris-lab/internal/utils"
)

type BarangHandler struct {
	DB *gorm.DB
}

func NewBarangHandler(db *gorm.DB) *BarangHandler {
	return &BarangHandler{DB: db}
}

// GetAll -> GET /api/barang?page=1&per_page=10&search=kata&kategori_id=1
// Endpoint ini yang memenuhi syarat "minimal 1 endpoint daftar dengan pagination dan pencarian/filter".
func (h *BarangHandler) GetAll(c fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	if page < 1 {
		page = 1
	}
	perPage, _ := strconv.Atoi(c.Query("per_page", "10"))
	if perPage < 1 || perPage > 100 {
		perPage = 10
	}
	search := c.Query("search", "")
	kategoriID := c.Query("kategori_id", "")

	query := h.DB.Model(&model.Barang{}).Preload("Kategori")

	if search != "" {
		like := "%" + search + "%"
		query = query.Where("nama LIKE ? OR kode_barang LIKE ?", like, like)
	}
	if kategoriID != "" {
		query = query.Where("kategori_id = ?", kategoriID)
	}

	var total int64
	query.Count(&total)

	var barangs []model.Barang
	offset := (page - 1) * perPage
	if err := query.Order("id desc").Limit(perPage).Offset(offset).Find(&barangs).Error; err != nil {
		return utils.Fail(c, fiber.StatusInternalServerError, "Gagal mengambil data barang", nil)
	}

	totalPage := int(math.Ceil(float64(total) / float64(perPage)))
	meta := utils.PaginationMeta{
		Page:      page,
		PerPage:   perPage,
		TotalData: total,
		TotalPage: totalPage,
	}

	return utils.SuccessWithMeta(c, fiber.StatusOK, "Berhasil mengambil data barang", barangs, meta)
}

// GetByID -> GET /api/barang/:id
func (h *BarangHandler) GetByID(c fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return utils.Fail(c, fiber.StatusBadRequest, "ID tidak valid", nil)
	}

	var barang model.Barang
	if err := h.DB.Preload("Kategori").First(&barang, id).Error; err != nil {
		return utils.Fail(c, fiber.StatusNotFound, "Barang tidak ditemukan", nil)
	}
	return utils.Success(c, fiber.StatusOK, "Berhasil mengambil barang", barang)
}

// Create -> POST /api/barang (admin only)
func (h *BarangHandler) Create(c fiber.Ctx) error {
	var req dto.BarangRequest
	if err := c.Bind().Body(&req); err != nil {
		return utils.Fail(c, fiber.StatusBadRequest, "Body request tidak valid", nil)
	}
	if errs := utils.ValidateStruct(req); errs != nil {
		return utils.Fail(c, fiber.StatusUnprocessableEntity, "Validasi gagal", errs)
	}

	var kategori model.Kategori
	if err := h.DB.First(&kategori, req.KategoriID).Error; err != nil {
		return utils.Fail(c, fiber.StatusUnprocessableEntity, "Validasi gagal", fiber.Map{
			"kategori_id": "kategori tidak ditemukan",
		})
	}

	if h.kodeDipakai(req.KodeBarang, 0) {
		return utils.Fail(c, fiber.StatusUnprocessableEntity, "Validasi gagal", fiber.Map{
			"kode_barang": "kode barang sudah dipakai",
		})
	}

	barang := model.Barang{
		Nama:       req.Nama,
		KodeBarang: req.KodeBarang,
		Stok:       req.Stok,
		Kondisi:    req.Kondisi,
		KategoriID: req.KategoriID,
	}
	if err := h.DB.Create(&barang).Error; err != nil {
		return utils.Fail(c, fiber.StatusInternalServerError, "Gagal membuat barang, pastikan kode_barang belum dipakai", nil)
	}

	h.DB.Preload("Kategori").First(&barang, barang.ID)
	return utils.Success(c, fiber.StatusCreated, "Barang berhasil dibuat", barang)
}

// Update -> PUT /api/barang/:id (admin only)
func (h *BarangHandler) Update(c fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return utils.Fail(c, fiber.StatusBadRequest, "ID tidak valid", nil)
	}

	var barang model.Barang
	if err := h.DB.First(&barang, id).Error; err != nil {
		return utils.Fail(c, fiber.StatusNotFound, "Barang tidak ditemukan", nil)
	}

	var req dto.BarangRequest
	if err := c.Bind().Body(&req); err != nil {
		return utils.Fail(c, fiber.StatusBadRequest, "Body request tidak valid", nil)
	}
	if errs := utils.ValidateStruct(req); errs != nil {
		return utils.Fail(c, fiber.StatusUnprocessableEntity, "Validasi gagal", errs)
	}

	var kategori model.Kategori
	if err := h.DB.First(&kategori, req.KategoriID).Error; err != nil {
		return utils.Fail(c, fiber.StatusUnprocessableEntity, "Validasi gagal", fiber.Map{
			"kategori_id": "kategori tidak ditemukan",
		})
	}

	if h.kodeDipakai(req.KodeBarang, barang.ID) {
		return utils.Fail(c, fiber.StatusUnprocessableEntity, "Validasi gagal", fiber.Map{
			"kode_barang": "kode barang sudah dipakai",
		})
	}

	barang.Nama = req.Nama
	barang.KodeBarang = req.KodeBarang
	barang.Stok = req.Stok
	barang.Kondisi = req.Kondisi
	barang.KategoriID = req.KategoriID

	if err := h.DB.Save(&barang).Error; err != nil {
		return utils.Fail(c, fiber.StatusInternalServerError, "Gagal memperbarui barang", nil)
	}

	h.DB.Preload("Kategori").First(&barang, barang.ID)
	return utils.Success(c, fiber.StatusOK, "Barang berhasil diperbarui", barang)
}

// Delete -> DELETE /api/barang/:id (admin only)
func (h *BarangHandler) Delete(c fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return utils.Fail(c, fiber.StatusBadRequest, "ID tidak valid", nil)
	}

	var barang model.Barang
	if err := h.DB.First(&barang, id).Error; err != nil {
		return utils.Fail(c, fiber.StatusNotFound, "Barang tidak ditemukan", nil)
	}

	var count int64
	h.DB.Model(&model.Peminjaman{}).Where("barang_id = ?", id).Count(&count)
	if count > 0 {
		return utils.Fail(c, fiber.StatusUnprocessableEntity, "Barang punya riwayat peminjaman, tidak bisa dihapus", nil)
	}

	if err := h.DB.Delete(&barang).Error; err != nil {
		return utils.Fail(c, fiber.StatusInternalServerError, "Gagal menghapus barang", nil)
	}
	return utils.Success(c, fiber.StatusOK, "Barang berhasil dihapus", nil)
}

// kodeDipakai mengecek apakah kode_barang sudah dipakai barang lain.
func (h *BarangHandler) kodeDipakai(kode string, exceptID uint) bool {
	var n int64
	h.DB.Model(&model.Barang{}).Where("kode_barang = ? AND id <> ?", kode, exceptID).Count(&n)
	return n > 0
}
