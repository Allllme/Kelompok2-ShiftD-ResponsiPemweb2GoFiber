package repository

import (
	"gorm.io/gorm"

	"ruangbunyi/internal/model"
)

type AnggotaRepo struct {
	db *gorm.DB
}

func NewAnggotaRepo(db *gorm.DB) *AnggotaRepo {
	return &AnggotaRepo{db: db}
}

// Daftar mengembalikan satu halaman data beserta total seluruh data yang cocok.
func (r *AnggotaRepo) Daftar(cari, status string, halaman, perHalaman int) ([]model.Anggota, int64, error) {
	q := r.db.Model(&model.Anggota{})
	if cari != "" {
		kata := "%" + cari + "%"
		q = q.Where("nama LIKE ? OR email LIKE ?", kata, kata)
	}
	if status != "" {
		q = q.Where("status = ?", status)
	}
	// Session membuat kueri dasar aman dipakai dua kali (Count lalu Find).
	q = q.Session(&gorm.Session{})

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	data := []model.Anggota{}
	err := q.Order("id DESC").Limit(perHalaman).Offset((halaman - 1) * perHalaman).Find(&data).Error
	return data, total, err
}

func (r *AnggotaRepo) Cari(id uint) (*model.Anggota, error) {
	var a model.Anggota
	if err := r.db.First(&a, id).Error; err != nil {
		return nil, err
	}
	return &a, nil
}

// CariByPenggunaID dipakai untuk mengetahui data anggota milik akun yang login.
func (r *AnggotaRepo) CariByPenggunaID(penggunaID uint) (*model.Anggota, error) {
	var a model.Anggota
	if err := r.db.Where("pengguna_id = ?", penggunaID).First(&a).Error; err != nil {
		return nil, err
	}
	return &a, nil
}

func (r *AnggotaRepo) Buat(a *model.Anggota) error { return r.db.Create(a).Error }

// Ubah menyimpan perubahan anggota. Jika anggota punya akun, nama dan email akun ikut disamakan.
func (r *AnggotaRepo) Ubah(a *model.Anggota) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Save(a).Error; err != nil {
			return err
		}
		if a.PenggunaID != nil {
			return tx.Model(&model.Pengguna{}).
				Where("id = ?", *a.PenggunaID).
				Updates(map[string]any{"nama": a.Nama, "email": a.Email}).Error
		}
		return nil
	})
}

// Hapus menghapus anggota beserta akun loginnya (jika ada).
func (r *AnggotaRepo) Hapus(a *model.Anggota) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Delete(&model.Anggota{}, a.ID).Error; err != nil {
			return err
		}
		if a.PenggunaID != nil {
			return tx.Delete(&model.Pengguna{}, *a.PenggunaID).Error
		}
		return nil
	})
}
