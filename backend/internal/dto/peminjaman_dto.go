package dto

type PeminjamanRequest struct {
	BarangID      uint   `json:"barang_id" validate:"required,gt=0"`
	Jumlah        int    `json:"jumlah" validate:"required,gt=0"`
	Keperluan     string `json:"keperluan" validate:"required,min=3,max=255"`
	TanggalPinjam string `json:"tanggal_pinjam" validate:"required"` // format: 2006-01-02
}

// StatusUpdateRequest dipakai admin untuk approve/reject peminjaman.
type StatusUpdateRequest struct {
	Status string `json:"status" validate:"required,oneof=disetujui ditolak dikembalikan"`
}
