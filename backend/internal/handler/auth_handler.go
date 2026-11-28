package handler

import (
	"errors"
	"strings"

	"github.com/gofiber/fiber/v3"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"ruangbunyi/internal/auth"
	"ruangbunyi/internal/model"
	"ruangbunyi/internal/repository"
	"ruangbunyi/internal/validasi"
)

// Pesan sama untuk email salah dan kata sandi salah agar tidak membocorkan email yang terdaftar.
const pesanLoginGagal = "Email atau kata sandi tidak sesuai"

type PermintaanRegistrasi struct {
	Nama      string `json:"nama" validate:"required,max=100"`
	Email     string `json:"email" validate:"required,email,max=100"`
	KataSandi string `json:"kata_sandi" validate:"required,min=8,max=72"`
}

type PermintaanLogin struct {
	Email     string `json:"email" validate:"required,email"`
	KataSandi string `json:"kata_sandi" validate:"required"`
}

type AuthHandler struct {
	pengguna *repository.PenggunaRepo
	anggota  *repository.AnggotaRepo
	rahasia  string
	ttlMenit int
}

func NewAuthHandler(p *repository.PenggunaRepo, a *repository.AnggotaRepo, rahasia string, ttlMenit int) *AuthHandler {
	return &AuthHandler{pengguna: p, anggota: a, rahasia: rahasia, ttlMenit: ttlMenit}
}

// adalahGalatDuplikat mendeteksi pelanggaran kolom unik (mis. email sudah dipakai).
func adalahGalatDuplikat(err error) bool {
	pesan := strings.ToLower(err.Error())
	return strings.Contains(pesan, "duplicate") || strings.Contains(pesan, "unique")
}

// dataPengguna menyusun data akun yang aman dikirim ke klien (tanpa kata sandi).
func dataPengguna(p *model.Pengguna, anggotaID uint) fiber.Map {
	var idAnggota any
	if anggotaID != 0 {
		idAnggota = anggotaID
	}
	return fiber.Map{
		"id":         p.ID,
		"nama":       p.Nama,
		"email":      p.Email,
		"peran":      p.Peran,
		"anggota_id": idAnggota,
	}
}

// POST /api/auth/registrasi
// Peran selalu "anggota". Peran tidak dibaca dari body sehingga publik tidak bisa menjadi admin.
func (h *AuthHandler) Registrasi(c fiber.Ctx) error {
	var req PermintaanRegistrasi
	if err := c.Bind().JSON(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Format data tidak valid")
	}
	if g := validasi.Periksa(req); g != nil {
		return galatValidasi(c, g)
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.KataSandi), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	email := strings.ToLower(strings.TrimSpace(req.Email))
	nama := strings.TrimSpace(req.Nama)

	pengguna := model.Pengguna{Nama: nama, Email: email, KataSandi: string(hash), Peran: "anggota"}
	anggota := model.Anggota{Nama: nama, Email: email, Status: "aktif"}

	if err := h.pengguna.BuatDenganAnggota(&pengguna, &anggota); err != nil {
		if adalahGalatDuplikat(err) {
			return fiber.NewError(fiber.StatusUnprocessableEntity, "Email sudah terdaftar")
		}
		return err
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"sukses": true,
		"pesan":  "Registrasi berhasil",
		"data":   dataPengguna(&pengguna, anggota.ID),
	})
}

// POST /api/auth/login
func (h *AuthHandler) Login(c fiber.Ctx) error {
	var req PermintaanLogin
	if err := c.Bind().JSON(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Format data tidak valid")
	}
	if g := validasi.Periksa(req); g != nil {
		return galatValidasi(c, g)
	}

	email := strings.ToLower(strings.TrimSpace(req.Email))
	pengguna, err := h.pengguna.CariByEmail(email)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fiber.NewError(fiber.StatusUnauthorized, pesanLoginGagal)
		}
		return err
	}

	if bcrypt.CompareHashAndPassword([]byte(pengguna.KataSandi), []byte(req.KataSandi)) != nil {
		return fiber.NewError(fiber.StatusUnauthorized, pesanLoginGagal)
	}

	// Cari data anggota milik akun ini (admin biasanya tidak punya).
	var anggotaID uint
	anggota, err := h.anggota.CariByPenggunaID(pengguna.ID)
	switch {
	case err == nil:
		if anggota.Status == "nonaktif" {
			return fiber.NewError(fiber.StatusForbidden, "Keanggotaan Anda sedang dinonaktifkan")
		}
		anggotaID = anggota.ID
	case !errors.Is(err, gorm.ErrRecordNotFound):
		return err
	}

	token, err := auth.TerbitkanToken(pengguna.ID, pengguna.Peran, anggotaID, h.rahasia, h.ttlMenit)
	if err != nil {
		return err
	}

	return c.JSON(fiber.Map{
		"sukses": true,
		"pesan":  "Login berhasil",
		"data": fiber.Map{
			"token":    token,
			"tipe":     "Bearer",
			"pengguna": dataPengguna(pengguna, anggotaID),
		},
	})
}

// GET /api/auth/profil (butuh middleware Autentikasi)
func (h *AuthHandler) Profil(c fiber.Ctx) error {
	id, _ := c.Locals("id_pengguna").(uint)
	pengguna, err := h.pengguna.CariByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fiber.NewError(fiber.StatusNotFound, "Pengguna tidak ditemukan")
		}
		return err
	}

	anggotaID, _ := c.Locals("id_anggota").(uint)
	return c.JSON(fiber.Map{"sukses": true, "data": dataPengguna(pengguna, anggotaID)})
}

// POST /api/auth/logout
// JWT tidak disimpan di server, jadi logout dilakukan dengan menghapus token di frontend.
func (h *AuthHandler) Logout(c fiber.Ctx) error {
	return c.JSON(fiber.Map{"sukses": true, "pesan": "Logout berhasil"})
}
