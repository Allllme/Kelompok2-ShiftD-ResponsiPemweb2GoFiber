package handler

import "github.com/gofiber/fiber/v3"

func Status(c fiber.Ctx) error {
    return c.JSON(fiber.Map{
        "sukses": true,
        "data": fiber.Map{
            "layanan": "RuangBunyi API",
            "status":  "berjalan",
        },
    })
}
