package middleware

import (
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v3"

	"ruangbunyi/internal/auth"
)

// Autentikasi memeriksa header "Authorization: Bearer <token>".
// Jika sah, menyimpan data pengguna ke c.Locals untuk dipakai handler berikutnya:
//
//	c.Locals("id_pengguna").(uint)
//	c.Locals("peran").(string)
//	c.Locals("id_anggota").(uint)   // 0 jika akun tidak punya data anggota
func Autentikasi(rahasia string) fiber.Handler {
	return func(c fiber.Ctx) error {
		header := c.Get("Authorization")
		if header == "" {
			return fiber.NewError(fiber.StatusUnauthorized, "Anda belum login")
		}

		bagian := strings.Fields(header)
		if len(bagian) != 2 || bagian[0] != "Bearer" {
			return fiber.NewError(fiber.StatusUnauthorized, "Format header Authorization tidak sesuai")
		}

		klaim, err := auth.PeriksaToken(bagian[1], rahasia)
		if err != nil {
			return fiber.NewError(fiber.StatusUnauthorized, "Token tidak valid atau sudah kedaluwarsa")
		}

		id, err := strconv.ParseUint(klaim.Subject, 10, 64)
		if err != nil {
			return fiber.NewError(fiber.StatusUnauthorized, "Isi token tidak sesuai")
		}

		c.Locals("id_pengguna", uint(id))
		c.Locals("peran", klaim.Peran)
		c.Locals("id_anggota", klaim.AnggotaID)
		return c.Next()
	}
}

// HanyaPeran membatasi akses ke peran tertentu, selain itu dijawab 403.
// Harus dipasang SETELAH Autentikasi dan SEBELUM handler pada rute:
//
//	r.Delete("/:id", masuk, admin, handler.Hapus)
func HanyaPeran(diizinkan ...string) fiber.Handler {
	return func(c fiber.Ctx) error {
		peran, _ := c.Locals("peran").(string)
		for _, p := range diizinkan {
			if p == peran {
				return c.Next()
			}
		}
		return fiber.NewError(fiber.StatusForbidden, "Anda tidak berwenang mengakses sumber daya ini")
	}
}
