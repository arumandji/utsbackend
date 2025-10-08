package repository

import (
	"PBL_Tugas4/database"
	"PBL_Tugas4/app/model"
	
)

func GetAllAlumniIndustri() ([]models.Alumni, error) {
	rows, err := database.DB.Query(`
		SELECT nama, jurusan, tahun_lulus, bidang_industri, tanggal_mulai_kerja
		FROM alumni 
		INNER JOIN pekerjaan_alumni
		ON alumni.id = pekerjaan_alumni.id
		WHERE tahun_lulus >= 2023;`)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var coba []models.Alumni
	for rows.Next() {
		var a models.AlumniIndustri
		if err := rows.Scan(&a.Nama, &a.Jurusan, &a.TahunLulus,
			&a.BidangIndustri, &a.TanggalMulaiKerja); err != nil {
			return nil, err
		}
		// Convert AlumniIndustri to Alumni
		alumni := models.Alumni{
			ID:         a.ID,
			Nama:       a.Nama,
			Jurusan:    a.Jurusan,
			TahunLulus: a.TahunLulus,
		}
		coba = append(coba, alumni)
	}

	return coba, nil
}


