package main

import (
	"errors"
	"log"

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

	log.Fatal(app.Listen(":" + cfg.Port))
}
