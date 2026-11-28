package model

import "time"

// Pengguna adalah akun untuk login. Peran: "admin" atau "anggota".
type Pengguna struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Nama      string    `gorm:"size:100;not null" json:"nama"`
	Email     string    `gorm:"size:100;not null;uniqueIndex" json:"email"`
	KataSandi string    `gorm:"size:255;not null" json:"-"` // hash bcrypt, tidak pernah dikirim ke klien
	Peran     string    `gorm:"size:20;not null;default:anggota" json:"peran"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (Pengguna) TableName() string { return "pengguna" }
