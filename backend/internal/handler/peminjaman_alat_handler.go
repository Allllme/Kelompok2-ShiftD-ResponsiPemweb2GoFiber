package handler

import (
	"errors"
	"math"
	"time"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"

	"ruangbunyi/internal/model"
	"ruangbunyi/internal/repository"
	"ruangbunyi/internal/validasi"
)

type PermintaanBuatPeminjaman struct {
	AlatMusikID           uint   `json:"alat_musik_id" validate:"required,gt=0"`
	Jumlah                int    `json:"jumlah" validate:"required,gt=0"`
	TanggalRencanaKembali string `json:"tanggal_rencana_kembali" validate:"required"`
}

type PermintaanUbahPengajuan struct {
	AlatMusikID           uint   `json:"alat_musik_id" validate:"required,gt=0"`
	Jumlah                int    `json:"jumlah" validate:"required,gt=0"`
	TanggalRencanaKembali string `json:"tanggal_rencana_kembali" validate:"required"`
}

type PermintaanProsesPeminjaman struct {
	Status string `json:"status" validate:"required,oneof=dipinjam dikembalikan ditolak"`
}

type PeminjamanAlatHandler struct {
	repo *repository.PeminjamanAlatRepo
}

func NewPeminjamanAlatHandler(r *repository.PeminjamanAlatRepo) *PeminjamanAlatHandler {
	return &PeminjamanAlatHandler{repo: r}
}

func (h *PeminjamanAlatHandler) tanggalKembali(c fiber.Ctx, nilai string) (time.Time, error) {
	tanggal, err := time.ParseInLocation("2006-01-02", nilai, time.Local)
	if err != nil {
		return time.Time{}, galatValidasi(c, []validasi.GalatField{{
			Field: "tanggal_rencana_kembali", Pesan: "format harus YYYY-MM-DD",
		}})
	}
	hariIni := time.Now()
	hariIni = time.Date(hariIni.Year(), hariIni.Month(), hariIni.Day(), 0, 0, 0, 0, hariIni.Location())
	if tanggal.Before(hariIni) {
		return time.Time{}, galatValidasi(c, []validasi.GalatField{{
			Field: "tanggal_rencana_kembali", Pesan: "tidak boleh sebelum hari ini",
		}})
	}
	return tanggal, nil
}

func (h *PeminjamanAlatHandler) Daftar(c fiber.Ctx) error {
	anggotaID, _ := c.Locals("id_anggota").(uint)
	if c.Locals("peran") == "anggota" && anggotaID == 0 {
		return fiber.NewError(fiber.StatusForbidden, "Akun anggota tidak memiliki data keanggotaan")
	}
	status := c.Query("status")
	if status != "" && status != "diajukan" && status != "dipinjam" && status != "dikembalikan" && status != "ditolak" {
		return fiber.NewError(fiber.StatusBadRequest, "Status peminjaman tidak dikenal")
	}
	halaman := angkaQuery(c, "halaman", 1)
	perHalaman := angkaQuery(c, "per_halaman", 10)
	if perHalaman > 100 {
		perHalaman = 100
	}

	if c.Locals("peran") == "admin" {
		anggotaID = 0
	}
	data, total, err := h.repo.Daftar(anggotaID, status, halaman, perHalaman)
	if err != nil {
		return err
	}
	return c.JSON(fiber.Map{
		"sukses": true,
		"data":   data,
		"meta": fiber.Map{
			"halaman":       halaman,
			"per_halaman":   perHalaman,
			"total":         total,
			"total_halaman": int(math.Ceil(float64(total) / float64(perHalaman))),
		},
	})
}

func (h *PeminjamanAlatHandler) Detail(c fiber.Ctx) error {
	id, err := ambilID(c)
	if err != nil {
		return err
	}
	p, err := h.repo.Cari(id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return fiber.NewError(fiber.StatusNotFound, "Peminjaman tidak ditemukan")
	}
	if err != nil {
		return err
	}
	if c.Locals("peran") != "admin" && p.AnggotaID != c.Locals("id_anggota") {
		return fiber.NewError(fiber.StatusForbidden, "Anda tidak berwenang mengakses peminjaman ini")
	}
	return c.JSON(fiber.Map{"sukses": true, "data": p})
}

func (h *PeminjamanAlatHandler) Buat(c fiber.Ctx) error {
	if c.Locals("peran") != "anggota" {
		return fiber.NewError(fiber.StatusForbidden, "Hanya anggota yang dapat mengajukan peminjaman")
	}
	anggotaID, _ := c.Locals("id_anggota").(uint)
	if anggotaID == 0 {
		return fiber.NewError(fiber.StatusForbidden, "Akun anggota tidak memiliki data keanggotaan")
	}

	var req PermintaanBuatPeminjaman
	if err := c.Bind().JSON(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Format data tidak valid")
	}
	if g := validasi.Periksa(req); g != nil {
		return galatValidasi(c, g)
	}
	tanggalKembali, err := h.tanggalKembali(c, req.TanggalRencanaKembali)
	if err != nil {
		return err
	}
	sekarang := time.Now()
	p := model.PeminjamanAlat{
		AlatMusikID: req.AlatMusikID, AnggotaID: anggotaID, Jumlah: req.Jumlah,
		TanggalPinjam:         time.Date(sekarang.Year(), sekarang.Month(), sekarang.Day(), 0, 0, 0, 0, sekarang.Location()),
		TanggalRencanaKembali: tanggalKembali, Status: "diajukan",
	}
	if err := h.repo.Buat(&p); err != nil {
		if errors.Is(err, repository.ErrStokPeminjaman) {
			return fiber.NewError(fiber.StatusConflict, "Stok alat musik tidak mencukupi")
		}
		if errors.Is(err, gorm.ErrRecordNotFound) || errors.Is(err, repository.ErrAlatPeminjaman) {
			return fiber.NewError(fiber.StatusUnprocessableEntity, "Alat musik tidak ditemukan")
		}
		return err
	}
	dibuat, err := h.repo.Cari(p.ID)
	if err != nil {
		return err
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"sukses": true, "data": dibuat})
}

func (h *PeminjamanAlatHandler) Ubah(c fiber.Ctx) error {
	id, err := ambilID(c)
	if err != nil {
		return err
	}
	if c.Locals("peran") == "admin" {
		var req PermintaanProsesPeminjaman
		if err := c.Bind().JSON(&req); err != nil {
			return fiber.NewError(fiber.StatusBadRequest, "Format data tidak valid")
		}
		if g := validasi.Periksa(req); g != nil {
			return galatValidasi(c, g)
		}
		if err := h.repo.Proses(id, req.Status); err != nil {
			return h.galatOperasi(err)
		}
	} else {
		var req PermintaanUbahPengajuan
		if err := c.Bind().JSON(&req); err != nil {
			return fiber.NewError(fiber.StatusBadRequest, "Format data tidak valid")
		}
		if g := validasi.Periksa(req); g != nil {
			return galatValidasi(c, g)
		}
		tanggalKembali, err := h.tanggalKembali(c, req.TanggalRencanaKembali)
		if err != nil {
			return err
		}
		anggotaID, _ := c.Locals("id_anggota").(uint)
		if err := h.repo.UbahPengajuan(id, anggotaID, req.AlatMusikID, req.Jumlah, tanggalKembali); err != nil {
			return h.galatOperasi(err)
		}
	}
	p, err := h.repo.Cari(id)
	if err != nil {
		return err
	}
	return c.JSON(fiber.Map{"sukses": true, "data": p})
}

func (h *PeminjamanAlatHandler) Hapus(c fiber.Ctx) error {
	id, err := ambilID(c)
	if err != nil {
		return err
	}
	anggotaID, _ := c.Locals("id_anggota").(uint)
	admin := c.Locals("peran") == "admin"
	if err := h.repo.Hapus(id, anggotaID, admin); err != nil {
		return h.galatOperasi(err)
	}
	return c.JSON(fiber.Map{"sukses": true, "pesan": "Peminjaman dihapus"})
}

func (h *PeminjamanAlatHandler) galatOperasi(err error) error {
	switch {
	case errors.Is(err, repository.ErrPeminjamanTidakDitemukan), errors.Is(err, gorm.ErrRecordNotFound):
		return fiber.NewError(fiber.StatusNotFound, "Peminjaman tidak ditemukan")
	case errors.Is(err, repository.ErrBukanPemilik):
		return fiber.NewError(fiber.StatusForbidden, "Anda tidak berwenang mengakses peminjaman ini")
	case errors.Is(err, repository.ErrStokPeminjaman):
		return fiber.NewError(fiber.StatusConflict, "Stok alat musik tidak mencukupi")
	case errors.Is(err, repository.ErrAlatPeminjaman):
		return fiber.NewError(fiber.StatusUnprocessableEntity, "Alat musik tidak ditemukan")
	case errors.Is(err, repository.ErrStatusPeminjaman):
		return fiber.NewError(fiber.StatusConflict, "Operasi tidak diizinkan untuk status peminjaman ini")
	default:
		return err
	}
}
