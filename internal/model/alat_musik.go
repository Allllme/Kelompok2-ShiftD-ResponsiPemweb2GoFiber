package model

import "time"

type AlatMusik struct {
    ID         uint      `gorm:"primaryKey" json:"id"`
    Nama       string    `gorm:"size:100;not null" json:"nama"`
    Jenis      string    `gorm:"size:50;not null;index" json:"jenis"`
    Merek      string    `gorm:"size:50" json:"merek"`
    Kondisi    string    `gorm:"size:20;not null;default:baik" json:"kondisi"`
    Stok       int       `gorm:"not null;default:0" json:"stok"`
    Keterangan string    `gorm:"type:text" json:"keterangan"`
    CreatedAt  time.Time `json:"created_at"`
    UpdatedAt  time.Time `json:"updated_at"`
}

func (AlatMusik) TableName() string { return "alat_musik" }
