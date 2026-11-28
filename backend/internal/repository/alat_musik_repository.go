package repository

import (
    "gorm.io/gorm"

    "ruangbunyi/internal/model"
)

type AlatMusikRepo struct {
    db *gorm.DB
}

func NewAlatMusikRepo(db *gorm.DB) *AlatMusikRepo {
    return &AlatMusikRepo{db: db}
}

// Daftar mengembalikan satu halaman data beserta total seluruh data yang cocok.
func (r *AlatMusikRepo) Daftar(cari, jenis string, halaman, perHalaman int) ([]model.AlatMusik, int64, error) {
    q := r.db.Model(&model.AlatMusik{})
    if cari != "" {
        kata := "%" + cari + "%"
        q = q.Where("nama LIKE ? OR merek LIKE ?", kata, kata)
    }
    if jenis != "" {
        q = q.Where("jenis = ?", jenis)
    }

    var total int64
    if err := q.Count(&total).Error; err != nil {
        return nil, 0, err
    }

    data := []model.AlatMusik{}
    err := q.Order("id DESC").Limit(perHalaman).Offset((halaman - 1) * perHalaman).Find(&data).Error
    return data, total, err
}

func (r *AlatMusikRepo) Cari(id uint) (*model.AlatMusik, error) {
    var a model.AlatMusik
    if err := r.db.First(&a, id).Error; err != nil {
        return nil, err
    }
    return &a, nil
}

func (r *AlatMusikRepo) Buat(a *model.AlatMusik) error { return r.db.Create(a).Error }

func (r *AlatMusikRepo) Ubah(a *model.AlatMusik) error { return r.db.Save(a).Error }

func (r *AlatMusikRepo) Hapus(id uint) error {
    return r.db.Delete(&model.AlatMusik{}, id).Error
}

