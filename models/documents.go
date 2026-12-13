package models

import "time"

// Dokumen menyimpan semua informasi dokumen termasuk hasil enkripsi AES+RSA
// dalam satu tabel sesuai desain database ERD.
type Dokumen struct {
	IDDokumen       uint      `gorm:"primaryKey;column:id_dokumen" json:"id_dokumen"`
	IDUser          uint      `gorm:"column:id_user" json:"id_user"`
	NamaDokumen     string    `gorm:"column:nama_dokumen" json:"nama_dokumen"`
	Kategori        string    `gorm:"column:kategori;default:'Lainnya'" json:"kategori"`
	UkuranFile      int64     `gorm:"column:ukuran_file" json:"ukuran_file"`
	TipeFile        string    `gorm:"column:tipe_file" json:"tipe_file"`
	EncryptedFile   string    `gorm:"column:encrypted_file" json:"encrypted_file"`
	EncryptedAESKey string    `gorm:"column:encrypted_aes_key;type:longtext" json:"encrypted_aes_key"`
	PublicKeyUsed   string    `gorm:"column:public_key_used;type:longtext" json:"public_key_used"`
	Status          string    `gorm:"column:status" json:"status"`
	CreatedAt       time.Time `gorm:"column:created_at" json:"created_at"`
}

// TableName menentukan nama tabel di database.
func (Dokumen) TableName() string {
	return "dokumen"
}
