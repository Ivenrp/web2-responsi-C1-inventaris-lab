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

// Konstanta default untuk pagination daftar barang.
const (
	defaultPage    = 1
	defaultPerPage = 10
	maxPerPage     = 100
)

// allowedSortFields membatasi kolom yang boleh dipakai untuk sorting,
// mencegah SQL injection melalui parameter sort_by.
var allowedSortFields = map[string]bool{
	"id": true, "nama": true, "kode_barang": true,
	"stok": true, "kondisi": true, "created_at": true,
}

type BarangHandler struct {
	DB *gorm.DB
}

func NewBarangHandler(db *gorm.DB) *BarangHandler {
	return &BarangHandler{DB: db}
}

// parsePagination mengekstrak parameter page dan per_page dari query string
// dan mengembalikan nilai yang sudah divalidasi.
func parsePagination(c fiber.Ctx) (page, perPage int) {
	page, _ = strconv.Atoi(c.Query("page", strconv.Itoa(defaultPage)))
	if page < 1 {
		page = defaultPage
	}
	perPage, _ = strconv.Atoi(c.Query("per_page", strconv.Itoa(defaultPerPage)))
	if perPage < 1 || perPage > maxPerPage {
		perPage = defaultPerPage
	}
	return
}

// parseSorting mengekstrak dan memvalidasi parameter sort_by dan order.
// Default: sort by id descending. Hanya kolom yang ada di allowedSortFields yang diterima.
func parseSorting(c fiber.Ctx) string {
	sortBy := c.Query("sort_by", "id")
	if !allowedSortFields[sortBy] {
		sortBy = "id"
	}
	order := c.Query("order", "desc")
	if order != "asc" && order != "desc" {
		order = "desc"
	}
	return sortBy + " " + order
}

// GetAll -> GET /api/barang?page=1&per_page=10&search=kata&kategori_id=1&kondisi=baik&sort_by=nama&order=asc
// Mendukung pagination, pencarian (nama/kode), filter kategori, filter kondisi, dan sorting.
func (h *BarangHandler) GetAll(c fiber.Ctx) error {
	page, perPage := parsePagination(c)
	search := c.Query("search", "")
	kategoriID := c.Query("kategori_id", "")
	kondisi := c.Query("kondisi", "")

	query := h.DB.Model(&model.Barang{}).Preload("Kategori")

	// Filter: pencarian berdasarkan nama atau kode barang
	if search != "" {
		like := "%" + search + "%"
		query = query.Where("nama LIKE ? OR kode_barang LIKE ?", like, like)
	}
	// Filter: berdasarkan kategori
	if kategoriID != "" {
		query = query.Where("kategori_id = ?", kategoriID)
	}
	// Filter: berdasarkan kondisi barang
	if kondisi != "" {
		query = query.Where("kondisi = ?", kondisi)
	}

	var total int64
	query.Count(&total)

	var barangs []model.Barang
	offset := (page - 1) * perPage
	orderClause := parseSorting(c)
	if err := query.Order(orderClause).Limit(perPage).Offset(offset).Find(&barangs).Error; err != nil {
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
// Mengembalikan detail satu barang beserta data kategori-nya (via Preload).
func (h *BarangHandler) GetByID(c fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return utils.Fail(c, fiber.StatusBadRequest, "ID tidak valid", nil)
	}

	var barang model.Barang
	if err := h.DB.Preload("Kategori").First(&barang, id).Error; err != nil {
		return utils.Fail(c, fiber.StatusNotFound, "Barang tidak ditemukan", nil)
	}
	return utils.Success(c, fiber.StatusOK, "Berhasil mengambil detail barang", barang)
}

// Create -> POST /api/barang (admin only)
// Membuat barang baru setelah memvalidasi input, mengecek keberadaan kategori,
// dan memastikan kode_barang belum dipakai.
func (h *BarangHandler) Create(c fiber.Ctx) error {
	var req dto.BarangRequest
	if err := c.Bind().Body(&req); err != nil {
		return utils.Fail(c, fiber.StatusBadRequest, "Body request tidak valid", nil)
	}
	if errs := utils.ValidateStruct(req); errs != nil {
		return utils.Fail(c, fiber.StatusUnprocessableEntity, "Validasi gagal", errs)
	}

	// Pastikan kategori yang dirujuk memang ada
	var kategori model.Kategori
	if err := h.DB.First(&kategori, req.KategoriID).Error; err != nil {
		return utils.Fail(c, fiber.StatusUnprocessableEntity, "Validasi gagal", fiber.Map{
			"kategori_id": "kategori tidak ditemukan",
		})
	}

	// Cek duplikasi kode barang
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
	return utils.Success(c, fiber.StatusCreated, "Barang berhasil ditambahkan", barang)
}

// Update -> PUT /api/barang/:id (admin only)
// Memperbarui data barang yang sudah ada setelah validasi lengkap.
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

	// Pastikan kategori baru ada
	var kategori model.Kategori
	if err := h.DB.First(&kategori, req.KategoriID).Error; err != nil {
		return utils.Fail(c, fiber.StatusUnprocessableEntity, "Validasi gagal", fiber.Map{
			"kategori_id": "kategori tidak ditemukan",
		})
	}

	// Cek duplikasi kode barang (kecuali milik barang ini sendiri)
	if h.kodeDipakai(req.KodeBarang, barang.ID) {
		return utils.Fail(c, fiber.StatusUnprocessableEntity, "Validasi gagal", fiber.Map{
			"kode_barang": "kode barang sudah dipakai oleh barang lain",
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
// Menghapus barang jika tidak memiliki riwayat peminjaman.
func (h *BarangHandler) Delete(c fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return utils.Fail(c, fiber.StatusBadRequest, "ID tidak valid", nil)
	}

	var barang model.Barang
	if err := h.DB.First(&barang, id).Error; err != nil {
		return utils.Fail(c, fiber.StatusNotFound, "Barang tidak ditemukan", nil)
	}

	// Cegah penghapusan barang yang masih punya riwayat peminjaman
	var count int64
	h.DB.Model(&model.Peminjaman{}).Where("barang_id = ?", id).Count(&count)
	if count > 0 {
		return utils.Fail(c, fiber.StatusUnprocessableEntity,
			"Barang tidak bisa dihapus karena masih memiliki riwayat peminjaman", nil)
	}

	if err := h.DB.Delete(&barang).Error; err != nil {
		return utils.Fail(c, fiber.StatusInternalServerError, "Gagal menghapus barang", nil)
	}
	return utils.Success(c, fiber.StatusOK, "Barang berhasil dihapus", nil)
}

// kodeDipakai mengecek apakah kode_barang sudah dipakai oleh barang lain.
// Parameter exceptID digunakan saat update agar tidak menganggap kode miliknya sendiri sebagai duplikat.
func (h *BarangHandler) kodeDipakai(kode string, exceptID uint) bool {
	var n int64
	h.DB.Model(&model.Barang{}).Where("kode_barang = ? AND id <> ?", kode, exceptID).Count(&n)
	return n > 0
}
