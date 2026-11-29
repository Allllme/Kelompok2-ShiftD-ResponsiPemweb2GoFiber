package router

import (
	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"

	"ruangbunyi/internal/config"
	"ruangbunyi/internal/handler"
	"ruangbunyi/internal/middleware"
	"ruangbunyi/internal/repository"
)

// Daftarkan memasang seluruh rute. Tiap anggota menambahkan rute bagiannya di sini.
func Daftarkan(app *fiber.App, db *gorm.DB, cfg config.Konfigurasi) {
	api := app.Group("/api")
	api.Get("/status", handler.Status)

	// Middleware bersama. Urutan di rute: masuk (cek token) -> admin (cek peran) -> handler.
	masuk := middleware.Autentikasi(cfg.JWTSecret)
	admin := middleware.HanyaPeran("admin")

	// Ramadhanu : /api/auth/*
	anggotaRepo := repository.NewAnggotaRepo(db)
	authHandler := handler.NewAuthHandler(repository.NewPenggunaRepo(db), anggotaRepo, cfg.JWTSecret, cfg.JWTTTLMenit)
	api.Post("/auth/registrasi", authHandler.Registrasi)
	api.Post("/auth/login", authHandler.Login)
	api.Get("/auth/profil", masuk, authHandler.Profil)
	api.Post("/auth/logout", masuk, authHandler.Logout)

	// Ramadhanu : /api/anggota (khusus admin)
	anggotaHandler := handler.NewAnggotaHandler(anggotaRepo)
	anggota := api.Group("/anggota")
	anggota.Get("/", masuk, admin, anggotaHandler.Daftar)
	anggota.Get("/:id", masuk, admin, anggotaHandler.Detail)
	anggota.Post("/", masuk, admin, anggotaHandler.Buat)
	anggota.Put("/:id", masuk, admin, anggotaHandler.Ubah)
	anggota.Delete("/:id", masuk, admin, anggotaHandler.Hapus)

	// Alma : /api/alat-musik
	alatHandler := handler.NewAlatMusikHandler(repository.NewAlatMusikRepo(db))
	alat := api.Group("/alat-musik")
	alat.Get("/", masuk, alatHandler.Daftar)
	alat.Get("/:id", masuk, alatHandler.Detail)
	alat.Post("/", masuk, admin, alatHandler.Buat)
	alat.Put("/:id", masuk, admin, alatHandler.Ubah)
	alat.Delete("/:id", masuk, admin, alatHandler.Hapus)

	// TODOx Thufail : /api/peminjaman
	peminjamanHandler := handler.NewPeminjamanAlatHandler(repository.NewPeminjamanAlatRepo(db))
	peminjaman := api.Group("/peminjaman")
	peminjaman.Get("/", masuk, peminjamanHandler.Daftar)
	peminjaman.Get("/:id", masuk, peminjamanHandler.Detail)
	peminjaman.Post("/", masuk, peminjamanHandler.Buat)
	peminjaman.Put("/:id", masuk, peminjamanHandler.Ubah)
	peminjaman.Delete("/:id", masuk, peminjamanHandler.Hapus)
}
