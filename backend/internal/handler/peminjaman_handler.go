package handler

import (
	"errors"
	"math"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"inventaris-lab/internal/dto"
	"inventaris-lab/internal/model"
	"inventaris-lab/internal/utils"
)

// errStokKurang adalah sentinel error untuk membedakan "stok kurang" dari error teknis
// lain di dalam transaksi UpdateStatus, supaya di luar transaksi kita tahu HTTP status
// apa yang harus dibalas.
var errStokKurang = errors.New("stok barang tidak mencukupi")
var errTransisi = errors.New("transisi status tidak diizinkan")

// validTransition: diajukan -> disetujui/ditolak, disetujui -> dikembalikan. Selain itu final.
func validTransition(from, to string) bool {
	switch from {
	case model.StatusDiajukan:
		return to == model.StatusDisetujui || to == model.StatusDitolak
	case model.StatusDisetujui:
		return to == model.StatusDikembalikan
	}
	return false
}

type PeminjamanHandler struct {
	DB *gorm.DB
}

func NewPeminjamanHandler(db *gorm.DB) *PeminjamanHandler {
	return &PeminjamanHandler{DB: db}
}

// GetAll -> GET /api/peminjaman?page=1&per_page=10&status=diajukan
// Admin melihat semua peminjaman; mahasiswa hanya melihat peminjamannya sendiri.
func (h *PeminjamanHandler) GetAll(c fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	if page < 1 {
		page = 1
	}
	perPage, _ := strconv.Atoi(c.Query("per_page", "10"))
	if perPage < 1 || perPage > 100 {
		perPage = 10
	}
	status := c.Query("status", "")

	role, _ := c.Locals("role").(string)
	userID, _ := c.Locals("user_id").(uint)

	query := h.DB.Model(&model.Peminjaman{}).Preload("Barang").Preload("User")

	if role != model.RoleAdmin {
		query = query.Where("user_id = ?", userID)
	}
	if status != "" {
		query = query.Where("status = ?", status)
	}

	var total int64
	query.Count(&total)

	var peminjamans []model.Peminjaman
	offset := (page - 1) * perPage
	if err := query.Order("id desc").Limit(perPage).Offset(offset).Find(&peminjamans).Error; err != nil {
		return utils.Fail(c, fiber.StatusInternalServerError, "Gagal mengambil data peminjaman", nil)
	}

	totalPage := int(math.Ceil(float64(total) / float64(perPage)))
	meta := utils.PaginationMeta{Page: page, PerPage: perPage, TotalData: total, TotalPage: totalPage}

	return utils.SuccessWithMeta(c, fiber.StatusOK, "Berhasil mengambil data peminjaman", peminjamans, meta)
}

// GetByID -> GET /api/peminjaman/:id
func (h *PeminjamanHandler) GetByID(c fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return utils.Fail(c, fiber.StatusBadRequest, "ID tidak valid", nil)
	}

	var peminjaman model.Peminjaman
	if err := h.DB.Preload("Barang").Preload("User").First(&peminjaman, id).Error; err != nil {
		return utils.Fail(c, fiber.StatusNotFound, "Peminjaman tidak ditemukan", nil)
	}

	role, _ := c.Locals("role").(string)
	userID, _ := c.Locals("user_id").(uint)
	if role != model.RoleAdmin && peminjaman.UserID != userID {
		return utils.Fail(c, fiber.StatusForbidden, "Anda tidak memiliki akses ke data ini", nil)
	}

	return utils.Success(c, fiber.StatusOK, "Berhasil mengambil peminjaman", peminjaman)
}

// Create -> POST /api/peminjaman (semua role yang login boleh mengajukan)
func (h *PeminjamanHandler) Create(c fiber.Ctx) error {
	var req dto.PeminjamanRequest
	if err := c.Bind().Body(&req); err != nil {
		return utils.Fail(c, fiber.StatusBadRequest, "Body request tidak valid", nil)
	}
	if errs := utils.ValidateStruct(req); errs != nil {
		return utils.Fail(c, fiber.StatusUnprocessableEntity, "Validasi gagal", errs)
	}

	tanggalPinjam, err := time.Parse("2006-01-02", req.TanggalPinjam)
	if err != nil {
		return utils.Fail(c, fiber.StatusUnprocessableEntity, "Validasi gagal", fiber.Map{
			"tanggal_pinjam": "format harus YYYY-MM-DD",
		})
	}

	var barang model.Barang
	if err := h.DB.First(&barang, req.BarangID).Error; err != nil {
		return utils.Fail(c, fiber.StatusUnprocessableEntity, "Validasi gagal", fiber.Map{
			"barang_id": "barang tidak ditemukan",
		})
	}
	if barang.Stok < req.Jumlah {
		return utils.Fail(c, fiber.StatusUnprocessableEntity, "Validasi gagal", fiber.Map{
			"jumlah": "stok barang tidak mencukupi",
		})
	}

	userID := c.Locals("user_id").(uint)
	peminjaman := model.Peminjaman{
		BarangID:      req.BarangID,
		UserID:        userID,
		Jumlah:        req.Jumlah,
		Keperluan:     req.Keperluan,
		TanggalPinjam: tanggalPinjam,
		Status:        model.StatusDiajukan,
	}

	if err := h.DB.Create(&peminjaman).Error; err != nil {
		return utils.Fail(c, fiber.StatusInternalServerError, "Gagal membuat peminjaman", nil)
	}

	h.DB.Preload("Barang").Preload("User").First(&peminjaman, peminjaman.ID)
	return utils.Success(c, fiber.StatusCreated, "Peminjaman berhasil diajukan", peminjaman)
}

// UpdateStatus -> PUT /api/peminjaman/:id/status (admin only)
// Admin approve ("disetujui"), reject ("ditolak"), atau tandai "dikembalikan".
func (h *PeminjamanHandler) UpdateStatus(c fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return utils.Fail(c, fiber.StatusBadRequest, "ID tidak valid", nil)
	}

	var peminjaman model.Peminjaman
	if err := h.DB.First(&peminjaman, id).Error; err != nil {
		return utils.Fail(c, fiber.StatusNotFound, "Peminjaman tidak ditemukan", nil)
	}

	var req dto.StatusUpdateRequest
	if err := c.Bind().Body(&req); err != nil {
		return utils.Fail(c, fiber.StatusBadRequest, "Body request tidak valid", nil)
	}
	if errs := utils.ValidateStruct(req); errs != nil {
		return utils.Fail(c, fiber.StatusUnprocessableEntity, "Validasi gagal", errs)
	}

	txErr := h.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&peminjaman, id).Error; err != nil {
			return err
		}
		if !validTransition(peminjaman.Status, req.Status) {
			return errTransisi
		}
		var barang model.Barang
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&barang, peminjaman.BarangID).Error; err != nil {
			return err
		}
		switch req.Status {
		case model.StatusDisetujui:
			if barang.Stok < peminjaman.Jumlah {
				return errStokKurang
			}
			barang.Stok -= peminjaman.Jumlah
			if err := tx.Save(&barang).Error; err != nil {
				return err
			}
		case model.StatusDikembalikan:
			barang.Stok += peminjaman.Jumlah
			if err := tx.Save(&barang).Error; err != nil {
				return err
			}
			now := time.Now()
			peminjaman.TanggalKembali = &now
		}
		peminjaman.Status = req.Status
		return tx.Save(&peminjaman).Error
	})

	if txErr != nil {
		if errors.Is(txErr, errTransisi) {
			return utils.Fail(c, fiber.StatusUnprocessableEntity, "Status tidak bisa diubah dari kondisi saat ini", nil)
		}
		if errors.Is(txErr, errStokKurang) {
			return utils.Fail(c, fiber.StatusUnprocessableEntity, "Stok barang tidak mencukupi", nil)
		}
		return utils.Fail(c, fiber.StatusInternalServerError, "Gagal memperbarui status peminjaman", nil)
	}

	h.DB.Preload("Barang").Preload("User").First(&peminjaman, peminjaman.ID)
	return utils.Success(c, fiber.StatusOK, "Status peminjaman berhasil diperbarui", peminjaman)
}

// Delete -> DELETE /api/peminjaman/:id (admin only, atau pemilik kalau masih status diajukan)
func (h *PeminjamanHandler) Delete(c fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return utils.Fail(c, fiber.StatusBadRequest, "ID tidak valid", nil)
	}

	var peminjaman model.Peminjaman
	if err := h.DB.First(&peminjaman, id).Error; err != nil {
		return utils.Fail(c, fiber.StatusNotFound, "Peminjaman tidak ditemukan", nil)
	}

	role, _ := c.Locals("role").(string)
	userID, _ := c.Locals("user_id").(uint)
	if role != model.RoleAdmin {
		if peminjaman.UserID != userID {
			return utils.Fail(c, fiber.StatusForbidden, "Anda tidak memiliki akses ke data ini", nil)
		}
		if peminjaman.Status != model.StatusDiajukan {
			return utils.Fail(c, fiber.StatusForbidden, "Peminjaman yang sudah diproses tidak bisa dibatalkan sendiri", nil)
		}
	}

	// Kalau yang dihapus masih berstatus disetujui, stok barang harus dikembalikan.
	delErr := h.DB.Transaction(func(tx *gorm.DB) error {
		if peminjaman.Status == model.StatusDisetujui {
			if err := tx.Model(&model.Barang{}).Where("id = ?", peminjaman.BarangID).
				Update("stok", gorm.Expr("stok + ?", peminjaman.Jumlah)).Error; err != nil {
				return err
			}
		}
		return tx.Delete(&peminjaman).Error
	})
	if delErr != nil {
		return utils.Fail(c, fiber.StatusInternalServerError, "Gagal menghapus peminjaman", nil)
	}
	return utils.Success(c, fiber.StatusOK, "Peminjaman berhasil dihapus", nil)
}
