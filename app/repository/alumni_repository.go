package repository

import (
	"PBL_Tugas4/app/model"
	"PBL_Tugas4/database"

	"database/sql"
	"time"
)

// Get all alumni
func GetAllAlumni(db *sql.DB) ([]models.Alumni, error) {
	rows, err := db.Query(`
		SELECT id, nim, nama, jurusan, angkatan, tahun_lulus, email, no_telepon, alamat, created_at, updated_at, is_delete, user_id
		FROM alumni 
		WHERE is_delete = false
		ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var alumniList []models.Alumni
	for rows.Next() {
		var a models.Alumni
		if err := rows.Scan(
			&a.ID, &a.NIM, &a.Nama, &a.Jurusan, &a.Angkatan, &a.TahunLulus,
			&a.Email, &a.NoTelepon, &a.Alamat, &a.CreatedAt, &a.UpdatedAt,
			&a.IsDelete, &a.UserID,
		); err != nil {
			return nil, err
		}
		alumniList = append(alumniList, a)
	}

	return alumniList, nil
}

func GetAlumniByID(id string) (*models.Alumni, error) {
	var a models.Alumni
	err := database.DB.QueryRow(`
		SELECT id, nim, nama, jurusan, angkatan, email, created_at, updated_at
		FROM alumni WHERE id = $1`, id).Scan(
		&a.ID, &a.NIM, &a.Nama, &a.Jurusan,
		&a.Angkatan, &a.Email, &a.CreatedAt, &a.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &a, nil
}

// Create alumni
func CreateAlumni(a *models.CreateAlumniRequest) (int, error) {
	var id int
	err := database.DB.QueryRow(`
		INSERT INTO alumni (nim, nama, jurusan, angkatan, tahun_lulus, email, no_telepon, alamat, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10) RETURNING id`,
		a.NIM, a.Nama, a.Jurusan, a.Angkatan, a.TahunLulus, a.Email,
		a.NoTelepon, a.Alamat, time.Now(), time.Now()).Scan(&id)
	if err != nil {
		return 0, err
	}
	return id, nil
}

func UpdateAlumni(db *sql.DB, id string, req *models.UpdateAlumniRequest) (*models.Alumni, error) {
	_, err := db.Exec(`
		UPDATE alumni
		SET nama=$1, jurusan=$2, angkatan=$3, email=$4, updated_at=$5
		WHERE id=$6`,
		req.Nama, req.Jurusan, req.Angkatan, req.Email, time.Now(), id)
	if err != nil {
		return nil, err
	}
	return GetAlumniByID(id)
}

func DeleteAlumni(id string) error {
	_, err := database.DB.Exec("DELETE FROM alumni WHERE id=$1", id)
	return err
}


