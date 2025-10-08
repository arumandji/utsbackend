package service

import (
    "PBL_Tugas4/app/repository"
    "github.com/gofiber/fiber/v2"
)

func GetAllAlumniIndustri(c *fiber.Ctx) error {
    coba, err := repository.GetAllAlumniIndustri()
    if err != nil {
        return c.Status(500).JSON(fiber.Map{"error": err.Error()})
    }
    return c.JSON(coba)
}
