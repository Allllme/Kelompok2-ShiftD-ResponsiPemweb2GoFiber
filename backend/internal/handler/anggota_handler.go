package handler

import (
	"errors"
	"math"
	"strings"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"

	"ruangbunyi/internal/model"
	"ruangbunyi/internal/repository"
	"ruangbunyi/internal/validasi"
)

type PermintaanAnggota struct {
	Nama    string `json:"nama" validate:"required,max=100"`
	Email   string `json:"email" validate:"required,email,max=100"`
	Telepon string `json:"telepon" validate:"max=20"`
	Posisi  string `json:"posisi" validate:"max=50"`
	Status  string `json:"status" validate:"required,oneof=aktif nonaktif"`
}

type AnggotaHandler struct {
	repo *repository.AnggotaRepo
}

func NewAnggotaHandler(r *repository.AnggotaRepo) *AnggotaHandler {
	return &AnggotaHandler{repo: r}
}

func (h *AnggotaHandler) cariAtau404(id uint) (*model.Anggota, error) {
	a, err := h.repo.Cari(id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fiber.NewError(fiber.StatusNotFound, "Anggota tidak ditemukan")
	}
	return a, err
}

// GET /api/anggota?cari=&status=&halaman=&per_halaman=
func (h *AnggotaHandler) Daftar(c fiber.Ctx) error {
	halaman := angkaQuery(c, "halaman", 1)
	perHalaman := angkaQuery(c, "per_halaman", 10)
	if perHalaman > 100 {
		perHalaman = 100
	}

	data, total, err := h.repo.Daftar(c.Query("cari"), c.Query("status"), halaman, perHalaman)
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

// GET /api/anggota/:id
func (h *AnggotaHandler) Detail(c fiber.Ctx) error {
	id, err := ambilID(c)
	if err != nil {
		return err
	}
	a, err := h.cariAtau404(id)
	if err != nil {
		return err
	}
	return c.JSON(fiber.Map{"sukses": true, "data": a})
}

// POST /api/anggota
func (h *AnggotaHandler) Buat(c fiber.Ctx) error {
	var req PermintaanAnggota
	if err := c.Bind().JSON(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Format data tidak valid")
	}
	if g := validasi.Periksa(req); g != nil {
		return galatValidasi(c, g)
	}

	a := model.Anggota{
		Nama:    strings.TrimSpace(req.Nama),
		Email:   strings.ToLower(strings.TrimSpace(req.Email)),
		Telepon: strings.TrimSpace(req.Telepon),
		Posisi:  strings.TrimSpace(req.Posisi),
		Status:  req.Status,
	}
	if err := h.repo.Buat(&a); err != nil {
		if adalahGalatDuplikat(err) {
			return fiber.NewError(fiber.StatusUnprocessableEntity, "Email sudah terdaftar")
		}
		return err
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"sukses": true, "data": a})
}

// PUT /api/anggota/:id
func (h *AnggotaHandler) Ubah(c fiber.Ctx) error {
	id, err := ambilID(c)
	if err != nil {
		return err
	}
	a, err := h.cariAtau404(id)
	if err != nil {
		return err
	}

	var req PermintaanAnggota
	if err := c.Bind().JSON(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Format data tidak valid")
	}
	if g := validasi.Periksa(req); g != nil {
		return galatValidasi(c, g)
	}

	a.Nama = strings.TrimSpace(req.Nama)
	a.Email = strings.ToLower(strings.TrimSpace(req.Email))
	a.Telepon = strings.TrimSpace(req.Telepon)
	a.Posisi = strings.TrimSpace(req.Posisi)
	a.Status = req.Status

	if err := h.repo.Ubah(a); err != nil {
		if adalahGalatDuplikat(err) {
			return fiber.NewError(fiber.StatusUnprocessableEntity, "Email sudah dipakai")
		}
		return err
	}
	return c.JSON(fiber.Map{"sukses": true, "data": a})
}

// DELETE /api/anggota/:id
func (h *AnggotaHandler) Hapus(c fiber.Ctx) error {
	id, err := ambilID(c)
	if err != nil {
		return err
	}
	a, err := h.cariAtau404(id)
	if err != nil {
		return err
	}
	if err := h.repo.Hapus(a); err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "foreign key") {
			return fiber.NewError(fiber.StatusConflict, "Anggota masih dipakai pada data peminjaman")
		}
		return err
	}
	return c.JSON(fiber.Map{"sukses": true, "pesan": "Anggota dihapus"})
}
