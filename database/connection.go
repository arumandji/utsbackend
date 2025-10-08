package database

import (
	"database/sql"
	"fmt"
	"log"

	"PBL_Tugas4/config"

	_ "github.com/lib/pq"
)

var DB *sql.DB

func ConnectDB() {
	var err error

	host := config.GetEnv("DB_HOST", "localhost")
	port := config.GetEnv("DB_PORT", "5432")
	user := config.GetEnv("DB_USER", "postgres")
	pass := config.GetEnv("DB_PASSWORD", "12345678")
	name := config.GetEnv("DB_NAME", "alumni_db")

	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		host, user, pass, name, port)

	DB, err = sql.Open("postgres", dsn)
	if err != nil {
		log.Fatal("❌ Gagal koneksi ke database:", err)
	}

	if err = DB.Ping(); err != nil {
		log.Fatal("❌ Database tidak merespon:", err)
	}

	fmt.Println("✅ Berhasil konek ke PostgreSQL")
}
