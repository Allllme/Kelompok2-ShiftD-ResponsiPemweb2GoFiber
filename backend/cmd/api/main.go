package main

import (
	"errors"
	"log"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/logger"
	pemulih "github.com/gofiber/fiber/v3/middleware/recover"

	"ruangbunyi/internal/config"
	"ruangbunyi/internal/database"
	"ruangbunyi/internal/router"
)

func penangananGalat(c fiber.Ctx, err error) error {
	kode := fiber.StatusInternalServerError
	pesan := "Terjadi kesalahan pada server"

	var fe *fiber.Error
	if errors.As(err, &fe) {
		kode = fe.Code
		pesan = fe.Message
	} else {
		log.Println("galat:", err)
	}
	return c.Status(kode).JSON(fiber.Map{"sukses": false, "pesan": pesan})
}

// sajikanFrontend menyajikan hasil build frontend. Berkas yang ada dikirim apa adanya,
// jalur lain (mis. /alat-musik) dijawab index.html agar refresh halaman tidak 404.
// Jalur /api yang tidak dikenal tetap dijawab 404 berformat JSON.
func sajikanFrontend(dir string) fiber.Handler {
	akar, err := filepath.Abs(dir)
	if err != nil {
		akar = dir
	}
	return func(c fiber.Ctx) error {
		jalur := c.Path()
		if jalur == "/api" || strings.HasPrefix(jalur, "/api/") {
			return fiber.NewError(fiber.StatusNotFound, "Endpoint tidak ditemukan")
		}
		berkas := filepath.Join(akar, filepath.FromSlash(path.Clean("/"+jalur)))
		if info, err := os.Stat(berkas); err == nil && !info.IsDir() {
			return c.SendFile(berkas)
		}
		return c.SendFile(filepath.Join(akar, "index.html"))
	}
}
func main() {
	cfg := config.Muat()
	if len(cfg.JWTSecret) < 32 {
		log.Fatal("JWT_SECRET wajib diisi dengan teks acak minimal 32 karakter")
	}

	db, err := database.Sambung(cfg)
	if err != nil {
		log.Fatal("gagal terhubung ke database: ", err)
	}
	if err := database.Migrasi(db); err != nil {
		log.Fatal("gagal migrasi: ", err)
	}
	database.DataAwal(db, cfg) // akun demo admin dan anggota

	app := fiber.New(fiber.Config{ErrorHandler: penangananGalat})
	app.Use(pemulih.New())
	app.Use(logger.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: []string{"http://localhost:5173"},
	}))

	router.Daftarkan(app, db, cfg)
	app.Get("/*", sajikanFrontend(cfg.FrontendDir))

	log.Fatal(app.Listen(":" + cfg.Port))
}
