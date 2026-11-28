package router

import (
    "github.com/gofiber/fiber/v3"
    "gorm.io/gorm"

    "ruangbunyi/internal/handler"
    "ruangbunyi/internal/repository"
)

// Daftarkan memasang seluruh rute. Tiap anggota menambahkan rute bagiannya di sini.
func Daftarkan(app *fiber.App, db *gorm.DB) {
    api := app.Group("/api")
    api.Get("/status", handler.Status)

    // TODO Ramadhanu : /api/auth/*, /api/anggota

    // Alma : /api/alat-musik
    // Sementara belum dilindungi. Setelah middleware autentikasi tersedia, pasang
    // middleware.Autentikasi dan middleware.HanyaPeran("admin") SEBELUM handler.
    alatHandler := handler.NewAlatMusikHandler(repository.NewAlatMusikRepo(db))
    alat := api.Group("/alat-musik")
    alat.Get("/", alatHandler.Daftar)
    alat.Get("/:id", alatHandler.Detail)
    alat.Post("/", alatHandler.Buat)
    alat.Put("/:id", alatHandler.Ubah)
    alat.Delete("/:id", alatHandler.Hapus)

    // TODO Thufail   : /api/peminjaman
}
