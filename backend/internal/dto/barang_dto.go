package dto

// BarangRequest digunakan untuk validasi body request pada endpoint
// POST /api/barang (tambah) dan PUT /api/barang/:id (edit).
type BarangRequest struct {
	Nama       string `json:"nama" validate:"required,min=2,max=150"`                             // nama barang, wajib diisi
	KodeBarang string `json:"kode_barang" validate:"required,min=2,max=50"`                        // kode unik barang
	Stok       int    `json:"stok" validate:"gte=0"`                                               // jumlah stok, minimal 0
	Kondisi    string `json:"kondisi" validate:"required,oneof=baik 'rusak ringan' 'rusak berat'"` // kondisi fisik barang
	KategoriID uint   `json:"kategori_id" validate:"required,gt=0"`                                // ID kategori (harus ada di tabel kategoris)
}
