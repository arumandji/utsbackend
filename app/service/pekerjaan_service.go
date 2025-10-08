package service

import (
	"database/sql"
	"strconv"
	"time"

	"PBL_Tugas4/app/model"
	"PBL_Tugas4/app/repository"
	"PBL_Tugas4/database"

	"github.com/gofiber/fiber/v2"
)

// Get semua data pekerjaan (yang belum dihapus)
func GetPekerjaan(c *fiber.Ctx) error {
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
		SELECT id, alumni_id, nama_perusahaan, posisi_jabatan, bidang_industri,
			   lokasi_kerja, gaji_range, tanggal_mulai_kerja, tanggal_selesai_kerja,
			   status_pekerjaan, deskripsi_pekerjaan, created_at, updated_at
		FROM pekerjaan_alumni
		WHERE is_deleted = FALSE OR is_deleted IS NULL
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`, limit, offset)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Gagal ambil data pekerjaan"})
	}
	defer rows.Close()

	var list []models.Pekerjaan
	for rows.Next() {
		var p models.Pekerjaan
		if err := rows.Scan(
			&p.ID, &p.AlumniID, &p.NamaPerusahaan, &p.PosisiJabatan,
			&p.BidangIndustri, &p.LokasiKerja, &p.GajiRange,
			&p.TanggalMulaiKerja, &p.TanggalSelesaiKerja,
			&p.StatusPekerjaan, &p.DeskripsiPekerjaan,
			&p.CreatedAt, &p.UpdatedAt,
		); err != nil {
			return c.Status(500).JSON(fiber.Map{"error": "Gagal parsing data"})
		}
		list = append(list, p)
	}

	return c.JSON(fiber.Map{
		"page":  page,
		"limit": limit,
		"data":  list,
	})
}

// Get pekerjaan by ID
func GetPekerjaanByID(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "ID tidak valid"})
	}

	var p models.Pekerjaan
	err = database.DB.QueryRow(`
		SELECT id, alumni_id, nama_perusahaan, posisi_jabatan, bidang_industri,
			   lokasi_kerja, gaji_range, tanggal_mulai_kerja, tanggal_selesai_kerja,
			   status_pekerjaan, deskripsi_pekerjaan, created_at, updated_at
		FROM pekerjaan_alumni
		WHERE id = $1 AND (is_deleted = FALSE OR is_deleted IS NULL)
	`, id).Scan(
		&p.ID, &p.AlumniID, &p.NamaPerusahaan, &p.PosisiJabatan,
		&p.BidangIndustri, &p.LokasiKerja, &p.GajiRange,
		&p.TanggalMulaiKerja, &p.TanggalSelesaiKerja,
		&p.StatusPekerjaan, &p.DeskripsiPekerjaan,
		&p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return c.Status(404).JSON(fiber.Map{"error": "Pekerjaan tidak ditemukan"})
		}
		return c.Status(500).JSON(fiber.Map{"error": "Gagal mengambil data pekerjaan"})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Data pekerjaan berhasil diambil",
		"data":    p,
	})
}

// Get pekerjaan berdasarkan alumni_id
func GetPekerjaanByAlumniID(c *fiber.Ctx) error {
	alumniID, err := strconv.Atoi(c.Params("alumni_id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "alumni_id tidak valid"})
	}

	rows, err := database.DB.Query(`
		SELECT id, alumni_id, nama_perusahaan, posisi_jabatan, bidang_industri,
			   lokasi_kerja, gaji_range, tanggal_mulai_kerja, tanggal_selesai_kerja,
			   status_pekerjaan, deskripsi_pekerjaan, created_at, updated_at
		FROM pekerjaan_alumni
		WHERE alumni_id = $1 AND (is_deleted = FALSE OR is_deleted IS NULL)
		ORDER BY created_at DESC
	`, alumniID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Gagal mengambil data pekerjaan"})
	}
	defer rows.Close()

	var list []models.Pekerjaan
	for rows.Next() {
		var p models.Pekerjaan
		if err := rows.Scan(
			&p.ID, &p.AlumniID, &p.NamaPerusahaan, &p.PosisiJabatan,
			&p.BidangIndustri, &p.LokasiKerja, &p.GajiRange,
			&p.TanggalMulaiKerja, &p.TanggalSelesaiKerja,
			&p.StatusPekerjaan, &p.DeskripsiPekerjaan,
			&p.CreatedAt, &p.UpdatedAt,
		); err != nil {
			return c.Status(500).JSON(fiber.Map{"error": "Gagal parsing data pekerjaan"})
		}
		list = append(list, p)
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Data pekerjaan berdasarkan alumni berhasil diambil",
		"data":    list,
	})
}

// Create pekerjaan baru
func CreatePekerjaan(c *fiber.Ctx) error {
	var req models.Pekerjaan
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	id, err := repository.CreatePekerjaan(&req)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(201).JSON(fiber.Map{
		"id":      id,
		"message": "Pekerjaan berhasil ditambahkan",
	})
}

// Update pekerjaan
func UpdatePekerjaan(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "ID tidak valid"})
	}

	var input struct {
		AlumniID            int     `json:"alumni_id"`
		NamaPerusahaan      string  `json:"nama_perusahaan"`
		PosisiJabatan       string  `json:"posisi_jabatan"`
		BidangIndustri      string  `json:"bidang_industri"`
		LokasiKerja         string  `json:"lokasi_kerja"`
		GajiRange           string  `json:"gaji_range"`
		TanggalMulaiKerja   *string `json:"tanggal_mulai_kerja"`
		TanggalSelesaiKerja *string `json:"tanggal_selesai_kerja"`
		StatusPekerjaan     string  `json:"status_pekerjaan"`
		DeskripsiPekerjaan  string  `json:"deskripsi_pekerjaan"`
	}
	if err := c.BodyParser(&input); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Input tidak valid"})
	}

	_, err = database.DB.Exec(`
		UPDATE pekerjaan_alumni 
		SET alumni_id=$1, nama_perusahaan=$2, posisi_jabatan=$3, bidang_industri=$4, 
			lokasi_kerja=$5, gaji_range=$6, tanggal_mulai_kerja=$7, tanggal_selesai_kerja=$8, 
			status_pekerjaan=$9, deskripsi_pekerjaan=$10, updated_at=NOW()
		WHERE id=$11
	`, input.AlumniID, input.NamaPerusahaan, input.PosisiJabatan, input.BidangIndustri,
		input.LokasiKerja, input.GajiRange, input.TanggalMulaiKerja, input.TanggalSelesaiKerja,
		input.StatusPekerjaan, input.DeskripsiPekerjaan, id)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Gagal update pekerjaan"})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Pekerjaan berhasil diupdate",
	})
}

// Soft delete pekerjaan
func SoftDeletePekerjaan(c *fiber.Ctx) error {
	id := c.Params("id")
	now := time.Now()

	_, err := database.DB.Exec(`
		UPDATE pekerjaan_alumni
		SET is_deleted = TRUE, deleted_at = $1
		WHERE id = $2
	`, now, id)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Gagal soft delete pekerjaan"})
	}

	return c.JSON(fiber.Map{"message": "Pekerjaan berhasil dihapus (soft delete)"})
}

// Get pekerjaan yang sudah dihapus (trash)
func GetTrashedPekerjaan(c *fiber.Ctx) error {
	rows, err := database.DB.Query(`
    SELECT id, alumni_id, nama_perusahaan, posisi_jabatan, bidang_industri,
       lokasi_kerja, gaji_range, tanggal_mulai_kerja, tanggal_selesai_kerja,
       status_pekerjaan, deskripsi_pekerjaan, is_delete, created_at, updated_at
    FROM pekerjaan_alumni
    WHERE is_delete IS NOT NULL
    ORDER BY is_delete DESC;

	`)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Gagal ambil data pekerjaan terhapus"})
	}
	defer rows.Close()

	var list []models.Pekerjaan
	for rows.Next() {
		var p models.Pekerjaan
		if err := rows.Scan(&p.ID, &p.AlumniID, &p.NamaPerusahaan, &p.PosisiJabatan, &p.BidangIndustri, &p.LokasiKerja, &p.IsDelete); err != nil {
			return c.Status(500).JSON(fiber.Map{"error": "Gagal parsing data pekerjaan"})
		}
		list = append(list, p)
	}

	return c.JSON(fiber.Map{"data": list})
}

// Restore pekerjaan yang dihapus
func RestorePekerjaan(c *fiber.Ctx) error {
	id := c.Params("id")

	_, err := database.DB.Exec(`
		UPDATE pekerjaan_alumni
        SET is_delete = NULL
        WHERE id = $1;
	`, id)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Gagal restore pekerjaan"})
	}

	return c.JSON(fiber.Map{"message": "Pekerjaan berhasil direstore"})
}

// Hapus permanen pekerjaan
func HardDeletePekerjaan(c *fiber.Ctx) error {
	id := c.Params("id")

	_, err := database.DB.Exec(`
		DELETE FROM pekerjaan_alumni
		WHERE id = $1
	`, id)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Gagal hapus permanen pekerjaan"})
	}

	return c.JSON(fiber.Map{"message": "Pekerjaan berhasil dihapus permanen"})
}
