package service

import (
	"PBL_Tugas4/app/model"
	"PBL_Tugas4/app/repository"
	"PBL_Tugas4/database"
	
	"github.com/gofiber/fiber/v2"

)

func GetAlumni(c *fiber.Ctx) error {
    // Ambil query param, default page=1 limit=10
    page := c.QueryInt("page", 1)
    limit := c.QueryInt("limit", 10)
    if page < 1 {
        page = 1
    }
    if limit < 1 {
        limit = 10
    }
    offset := (page - 1) * limit

    rows, err := database.DB.Query(`
        SELECT id, nama, jurusan, tahun_lulus, created_at
        FROM alumni
        ORDER BY created_at DESC
        LIMIT $1 OFFSET $2
    `, limit, offset)
    if err != nil {
        return c.Status(500).JSON(fiber.Map{"error": "Gagal ambil data alumni"})
    }
    defer rows.Close()

    var alumni []models.Alumni
    for rows.Next() {
        var a models.Alumni
        if err := rows.Scan(&a.ID, &a.Nama, &a.Jurusan, &a.TahunLulus, &a.CreatedAt); err != nil {
            return c.Status(500).JSON(fiber.Map{"error": "Gagal parsing data"})
        }
        alumni = append(alumni, a)
    }

    return c.JSON(fiber.Map{
        "page":  page,
        "limit": limit,
        "data":  alumni,
    })
}


func GetAlumniByID(c *fiber.Ctx) error {
	id := c.Params("id")
	alumni, err := repository.GetAlumniByID(id)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(alumni)
}

func CreateAlumni(c *fiber.Ctx) error {
	var req models.CreateAlumniRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	alumni, err := repository.CreateAlumni(&req)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(201).JSON(alumni)
}

func UpdateAlumni(c *fiber.Ctx) error {
	id := c.Params("id")
	var req models.UpdateAlumniRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	alumni, err := repository.UpdateAlumni(database.DB, id, &req)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(alumni)
}


