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

// penangananGalat adalah error handler global dengan format respons konsisten.
// Detail galat internal tidak dikirim ke klien.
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

    db, err := database.Sambung(cfg)
    if err != nil {
        log.Fatal("gagal terhubung ke database: ", err)
    }
    if err := database.Migrasi(db); err != nil {
        log.Fatal("gagal migrasi: ", err)
    }

    app := fiber.New(fiber.Config{ErrorHandler: penangananGalat})
    app.Use(pemulih.New())
    app.Use(logger.New())
    app.Use(cors.New(cors.Config{
        AllowOrigins: []string{"http://localhost:5173"},
    }))

    router.Daftarkan(app, db)

    log.Fatal(app.Listen(":" + cfg.Port))
}
