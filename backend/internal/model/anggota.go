package model

import "time"

// Anggota adalah data keanggotaan sanggar.
// PenggunaID bernilai NULL jika anggota dicatat admin dan belum punya akun login.
type Anggota struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	PenggunaID *uint     `gorm:"uniqueIndex" json:"pengguna_id"`
	Nama       string    `gorm:"size:100;not null" json:"nama"`
	Email      string    `gorm:"size:100;not null;uniqueIndex" json:"email"`
	Telepon    string    `gorm:"size:20" json:"telepon"`
	Posisi     string    `gorm:"size:50" json:"posisi"`
	Status     string    `gorm:"size:20;not null;default:aktif" json:"status"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func (Anggota) TableName() string { return "anggota" }
