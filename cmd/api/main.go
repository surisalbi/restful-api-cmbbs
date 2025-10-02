package main

import (
	"fmt"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/surisalbi/backend-pembelajaran-guru/cmd/api/router"
	"github.com/surisalbi/backend-pembelajaran-guru/internal/repositories"
)

func init() {
	// Muat .env saat aplikasi dimulai
	if err := godotenv.Load(); err != nil {
		log.Println("Peringatan: Tidak ada file .env yang ditemukan. Menggunakan environment OS.")
	}
}

func main() {
    // Pastikan JWT_SECRET ada
    if os.Getenv("JWT_SECRET") == "" {
        log.Fatal("FATAL: JWT_SECRET tidak ditemukan. Harap isi di file .env atau environment.")
    }

    // Inisialisasi Koneksi DB dan Auto-Migrate Tabel
	repositories.InitDB() 

	r := gin.Default()

    // Panggil fungsi router SetupRouter
	router.SetupRouter(r)

	// Running server
	fmt.Println("Server berjalan di port :8080...")
	r.Run()
}