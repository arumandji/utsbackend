package main

import (
	"log"

	"PBL_Tugas4/config"
	"PBL_Tugas4/database"
	"PBL_Tugas4/route"
)

func main() {
	// Load environment variables
	config.LoadEnv()

	// Init logger
	config.InitLogger()

	// Koneksi database
	database.ConnectDB()

	// Inisialisasi Fiber
	app := config.SetupApp()

	// Setup routes
	router.SetupRoutes(app)

	// Ambil port dari .env (default: 3000)
	port := config.GetEnv("APP_PORT", "3000")

	// Start server
	log.Println("Server running on port", port)
	log.Fatal(app.Listen(":" + port))
}
