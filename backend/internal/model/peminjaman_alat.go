package model

import "time"

type PeminjamanAlat struct {
	ID                    uint       `gorm:"primaryKey" json:"id"`
	AlatMusikID           uint       `gorm:"not null;index" json:"alat_musik_id"`
	AnggotaID             uint       `gorm:"not null;index" json:"anggota_id"`
	Jumlah                int        `gorm:"not null" json:"jumlah"`
	TanggalPinjam         time.Time  `gorm:"type:date;not null" json:"tanggal_pinjam"`
	TanggalRencanaKembali time.Time  `gorm:"type:date;not null" json:"tanggal_rencana_kembali"`
	TanggalDikembalikan   *time.Time `gorm:"type:date" json:"tanggal_dikembalikan"`
	Status                string     `gorm:"size:20;not null;default:diajukan;index" json:"status"`
	AlatMusik             AlatMusik  `gorm:"foreignKey:AlatMusikID" json:"alat_musik"`
	Anggota               Anggota    `gorm:"foreignKey:AnggotaID" json:"anggota"`
	CreatedAt             time.Time  `json:"created_at"`
	UpdatedAt             time.Time  `json:"updated_at"`
}

func (PeminjamanAlat) TableName() string { return "peminjaman_alat" }
