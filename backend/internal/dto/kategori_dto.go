package dto

type KategoriRequest struct {
	Nama string `json:"nama" validate:"required,min=2,max=100"`
}
