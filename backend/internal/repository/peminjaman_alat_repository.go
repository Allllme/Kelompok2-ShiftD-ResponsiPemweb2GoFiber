package repository

import (
	"errors"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"ruangbunyi/internal/model"
)

var (
	ErrPeminjamanTidakDitemukan = errors.New("peminjaman tidak ditemukan")
	ErrBukanPemilik             = errors.New("bukan pemilik peminjaman")
	ErrStatusPeminjaman         = errors.New("status peminjaman tidak mengizinkan operasi ini")
	ErrStokPeminjaman           = errors.New("stok alat musik tidak mencukupi")
	ErrAlatPeminjaman           = errors.New("alat musik tidak ditemukan")
)

type PeminjamanAlatRepo struct {
	db *gorm.DB
}

func NewPeminjamanAlatRepo(db *gorm.DB) *PeminjamanAlatRepo {
	return &PeminjamanAlatRepo{db: db}
}

func (r *PeminjamanAlatRepo) Daftar(anggotaID uint, status string, halaman, perHalaman int) ([]model.PeminjamanAlat, int64, error) {
	q := r.db.Model(&model.PeminjamanAlat{})
	if anggotaID != 0 {
		q = q.Where("anggota_id = ?", anggotaID)
	}
	if status != "" {
		q = q.Where("status = ?", status)
	}
	q = q.Session(&gorm.Session{})

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	data := []model.PeminjamanAlat{}
	err := q.Preload("AlatMusik").Preload("Anggota").
		Order("id DESC").Limit(perHalaman).Offset((halaman - 1) * perHalaman).Find(&data).Error
	return data, total, err
}

func (r *PeminjamanAlatRepo) Cari(id uint) (*model.PeminjamanAlat, error) {
	var p model.PeminjamanAlat
	if err := r.db.Preload("AlatMusik").Preload("Anggota").First(&p, id).Error; err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *PeminjamanAlatRepo) Buat(p *model.PeminjamanAlat) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		var alat model.AlatMusik
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&alat, p.AlatMusikID).Error; err != nil {
			return err
		}
		if alat.Stok < p.Jumlah {
			return ErrStokPeminjaman
		}
		return tx.Create(p).Error
	})
}

func (r *PeminjamanAlatRepo) UbahPengajuan(id, anggotaID uint, alatMusikID uint, jumlah int, tanggalKembali time.Time) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		var p model.PeminjamanAlat
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&p, id).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrPeminjamanTidakDitemukan
			}
			return err
		}
		if p.AnggotaID != anggotaID {
			return ErrBukanPemilik
		}
		if p.Status != "diajukan" {
			return ErrStatusPeminjaman
		}

		var alat model.AlatMusik
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&alat, alatMusikID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrAlatPeminjaman
			}
			return err
		}
		if alat.Stok < jumlah {
			return ErrStokPeminjaman
		}

		return tx.Model(&p).Updates(map[string]any{
			"alat_musik_id":           alatMusikID,
			"jumlah":                  jumlah,
			"tanggal_rencana_kembali": tanggalKembali,
		}).Error
	})
}

func (r *PeminjamanAlatRepo) Proses(id uint, status string) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		var p model.PeminjamanAlat
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&p, id).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrPeminjamanTidakDitemukan
			}
			return err
		}

		switch {
		case p.Status == "diajukan" && status == "ditolak":
			return tx.Model(&p).Update("status", status).Error
		case p.Status == "diajukan" && status == "dipinjam":
			result := tx.Model(&model.AlatMusik{}).
				Where("id = ? AND stok >= ?", p.AlatMusikID, p.Jumlah).
				UpdateColumn("stok", gorm.Expr("stok - ?", p.Jumlah))
			if result.Error != nil {
				return result.Error
			}
			if result.RowsAffected == 0 {
				return ErrStokPeminjaman
			}
			return tx.Model(&p).Update("status", status).Error
		case p.Status == "dipinjam" && status == "dikembalikan":
			if err := tx.Model(&model.AlatMusik{}).Where("id = ?", p.AlatMusikID).
				UpdateColumn("stok", gorm.Expr("stok + ?", p.Jumlah)).Error; err != nil {
				return err
			}
			sekarang := time.Now()
			return tx.Model(&p).Updates(map[string]any{
				"status":               status,
				"tanggal_dikembalikan": time.Date(sekarang.Year(), sekarang.Month(), sekarang.Day(), 0, 0, 0, 0, sekarang.Location()),
			}).Error
		default:
			return ErrStatusPeminjaman
		}
	})
}

func (r *PeminjamanAlatRepo) Hapus(id, anggotaID uint, admin bool) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		var p model.PeminjamanAlat
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&p, id).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrPeminjamanTidakDitemukan
			}
			return err
		}
		if !admin && p.AnggotaID != anggotaID {
			return ErrBukanPemilik
		}
		if p.Status == "dipinjam" || (!admin && p.Status != "diajukan") {
			return ErrStatusPeminjaman
		}
		return tx.Delete(&p).Error
	})
}
