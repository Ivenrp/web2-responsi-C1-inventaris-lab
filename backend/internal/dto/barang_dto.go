package dto

type BarangRequest struct {
	Nama       string `json:"nama" validate:"required,min=2,max=150"`
	KodeBarang string `json:"kode_barang" validate:"required,min=2,max=50"`
	Stok       int    `json:"stok" validate:"gte=0"`
	Kondisi    string `json:"kondisi" validate:"required,oneof=baik 'rusak ringan' 'rusak berat'"`
	KategoriID uint   `json:"kategori_id" validate:"required,gt=0"`
}
