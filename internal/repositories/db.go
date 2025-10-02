package repositories

import (
	"fmt"
	"log"
	"os" // Sesuaikan nama modul

	"github.com/surisalbi/backend-pembelajaran-guru/internal/models"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

// getDSN mengambil kredensial dari Environment Variable
func getDSN() string {
	user := os.Getenv("DB_USER")
	pass := os.Getenv("DB_PASSWORD")
	host := os.Getenv("DB_HOST") 
	name := os.Getenv("DB_NAME")

	if user == "" || pass == "" || host == "" || name == "" {
		log.Fatal("FATAL: Variabel database tidak lengkap di environment.")
	}

	return fmt.Sprintf("%s:%s@tcp(%s)/%s?charset=utf8mb4&parseTime=True&loc=Local", user, pass, host, name)
}

func InitDB() {
	dsn := getDSN() 
	var err error
	
	DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Gagal terkoneksi ke database MySQL: %v", err)
	}

	fmt.Println("Koneksi database MySQL berhasil!")
	
	// Auto Migrate (Membuat/memperbarui tabel)
	err = DB.AutoMigrate(
        &models.User{}, 
        &models.Lesson{}, 
        &models.Quiz{}, 
        &models.QuizResult{},
        &models.Reflection{},
    )
    if err != nil {
        log.Fatalf("Gagal melakukan AutoMigrate: %v", err)
    }
}