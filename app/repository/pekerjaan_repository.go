package repository

import (
	"PBL_Tugas4/database"
	"PBL_Tugas4/app/model"
	"time"
	"database/sql"
)

type PekerjaanRepository struct{
	DB*sql.DB
}

// Get all pekerjaan
func GetAllPekerjaan() ([]models.Pekerjaan, error) {
	rows, err := database.DB.Query(`
		SELECT id, alumni_id, nama_perusahaan, posisi_jabatan, bidang_industri,
			   lokasi_kerja, gaji_range, tanggal_mulai_kerja, tanggal_selesai_kerja,
			   status_pekerjaan, deskripsi_pekerjaan, created_at, updated_at
		FROM pekerjaan_alumni 
		WHERE is_delete IS NULL
		ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []models.Pekerjaan
	for rows.Next() {
		var p models.Pekerjaan
		if err := rows.Scan(&p.ID, &p.AlumniID, &p.NamaPerusahaan, &p.PosisiJabatan,
			&p.BidangIndustri, &p.LokasiKerja, &p.GajiRange, &p.TanggalMulaiKerja,
			&p.TanggalSelesaiKerja, &p.StatusPekerjaan, &p.DeskripsiPekerjaan,
			&p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		list = append(list, p)
	}

	return list, nil
}

// Create pekerjaan
func CreatePekerjaan(p *models.Pekerjaan) (int, error) {
	var id int
	err := database.DB.QueryRow(`
		INSERT INTO pekerjaan_alumni 
		(alumni_id, nama_perusahaan, posisi_jabatan, bidang_industri, lokasi_kerja, 
		gaji_range, tanggal_mulai_kerja, tanggal_selesai_kerja, status_pekerjaan, deskripsi_pekerjaan, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12) RETURNING id`,
		p.AlumniID, p.NamaPerusahaan, p.PosisiJabatan, p.BidangIndustri,
		p.LokasiKerja, p.GajiRange, p.TanggalMulaiKerja, p.TanggalSelesaiKerja,
		p.StatusPekerjaan, p.DeskripsiPekerjaan, time.Now(), time.Now()).Scan(&id)
	if err != nil {
		return 0, err
	}
	return id, nil
}

// Update pekerjaan
func UpdatePekerjaan(id int, req *models.UpdatePekerjaanRequest) error {
	_, err := database.DB.Exec(`
		UPDATE pekerjaan_alumni
		SET nama_perusahaan=$1, posisi_jabatan=$2, bidang_industri=$3,
		    lokasi_kerja=$4, gaji_range=$5, tanggal_mulai_kerja=$6,
		    tanggal_selesai_kerja=$7, status_pekerjaan=$8, deskripsi_pekerjaan=$9,
		    updated_at=$10
		WHERE id=$11`,
		req.NamaPerusahaan, req.PosisiJabatan, req.BidangIndustri,
		req.LokasiKerja, req.GajiRange, req.TanggalMulaiKerja,
		req.TanggalSelesaiKerja, req.StatusPekerjaan, req.DeskripsiPekerjaan,
		time.Now(), id,
	)
	return err
}

// Delete pekerjaan
func DeletePekerjaan(id int) error {
	_, err := database.DB.Exec("DELETE FROM pekerjaan_alumni WHERE id=$1", id)
	return err
}


func (r *PekerjaanRepository) SoftDelete(id int, userID int, isAdmin bool) error {
	now := time.Now()

	if isAdmin {
		_, err := r.DB.Exec("UPDATE pekerjaan_alumni SET is_delete=$1 WHERE id=$2", now, id)
		return err
	}

	res, err := r.DB.Exec(`
		UPDATE pekerjaan_alumni p
		SET is_delete = $1
		from alumni a
		WHERE p.alumni_id = a.id AND p.id = $2 AND a.user_id = $3
		`, now, id, userID)
	if err != nil {
		return err
	}

	rows, _ := res.RowsAffected()
	if rows == 0 {
		return sql.ErrNoRows
	}
	return nil
}