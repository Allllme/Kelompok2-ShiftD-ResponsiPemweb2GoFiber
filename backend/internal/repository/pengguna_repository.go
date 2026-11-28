package repository

import (
	"gorm.io/gorm"

	"ruangbunyi/internal/model"
)

type PenggunaRepo struct {
	db *gorm.DB
}

func NewPenggunaRepo(db *gorm.DB) *PenggunaRepo {
	return &PenggunaRepo{db: db}
}

func (r *PenggunaRepo) CariByEmail(email string) (*model.Pengguna, error) {
	var p model.Pengguna
	if err := r.db.Where("email = ?", email).First(&p).Error; err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *PenggunaRepo) CariByID(id uint) (*model.Pengguna, error) {
	var p model.Pengguna
	if err := r.db.First(&p, id).Error; err != nil {
		return nil, err
	}
	return &p, nil
}

// BuatDenganAnggota membuat akun dan data anggotanya dalam satu transaksi.
// Jika salah satu gagal, keduanya dibatalkan.
func (r *PenggunaRepo) BuatDenganAnggota(p *model.Pengguna, a *model.Anggota) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(p).Error; err != nil {
			return err
		}
		a.PenggunaID = &p.ID
		return tx.Create(a).Error
	})
}
