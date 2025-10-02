package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/surisalbi/backend-pembelajaran-guru/internal/models"
	"github.com/surisalbi/backend-pembelajaran-guru/internal/repositories"
	"github.com/surisalbi/backend-pembelajaran-guru/pkg/utils"
	"gorm.io/gorm"
)

// CreateStudentByTeacher: Membuat akun siswa baru (Hanya dapat diakses oleh Guru)
func CreateStudentByTeacher(c *gin.Context) {
    // Definisi password default (minimal 6 karakter untuk bcrypt)
    const defaultPassword = "123456" 
    
    // Guru menginput Nama, Username
    var createReq struct {
        Name string `json:"name" binding:"required"`
        Username string `json:"username" binding:"required"`
    }

    if err := c.ShouldBindJSON(&createReq); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Input tidak valid. Username wajib diisi."})
        return
    }

    // Cek apakah username sudah ada
    var existingUser models.User
    // Menggunakan First() daripada Find() untuk efisiensi
    repositories.DB.Where("username = ?", createReq.Username).First(&existingUser) 
    if existingUser.ID != 0 {
        c.JSON(http.StatusConflict, gin.H{"error": "Username sudah digunakan"})
        return
    }

    // 1. Hashing Password Default
    hashedPassword, err := utils.HashPassword(defaultPassword)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memproses password"})
        return
    }

    // 2. Buat objek User
    student := models.User{
        Name:     createReq.Name,
        Username:     createReq.Username,
        PasswordHash: hashedPassword,
        Role:         "student", // Tetapkan role sebagai student
    }

    // 3. Simpan ke Database
    if result := repositories.DB.Create(&student); result.Error != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membuat akun siswa"})
        return
    }

    c.JSON(http.StatusCreated, gin.H{
        "message": "Akun Siswa berhasil dibuat", 
        "user_id": student.ID,
        "default_password": defaultPassword, // Beri tahu guru password default
    })
}


// GetAllStudents: Mengambil semua data siswa (Hanya untuk Role 'teacher')
func GetAllStudents(c *gin.Context) {
    var students []models.User
    
    // Ambil hanya user dengan role 'student'
    repositories.DB.Where("role = ?", "student").Find(&students)

    // Penting: Hapus password hash sebelum mengirim ke klien (sudah diatasi dengan json:"-" di model)
    c.JSON(http.StatusOK, students)
}

// GetStudentProfile: Mengambil data siswa tertentu (siswa atau guru)
func GetStudentProfile(c *gin.Context) {
    // Ambil ID dari URL (jika dipanggil guru) atau dari token (jika dipanggil siswa)
    paramID := c.Param("id")
    tokenUserID := c.MustGet("userID").(uint)
    tokenRole := c.MustGet("userRole").(string)

    var targetID uint
    
    // Jika ID dari URL tidak ada (siswa melihat diri sendiri)
    if paramID == "" {
        targetID = tokenUserID
    } else {
        id, err := strconv.ParseUint(paramID, 10, 32)
        if err != nil {
            c.JSON(http.StatusBadRequest, gin.H{"error": "ID tidak valid"})
            return
        }
        targetID = uint(id)

        // Keamanan: Jika user bukan guru, dia hanya boleh melihat profilnya sendiri
        if tokenRole != "teacher" && targetID != tokenUserID {
            c.JSON(http.StatusForbidden, gin.H{"error": "Akses ditolak. Anda hanya dapat melihat profil Anda sendiri."})
            return
        }
    }

    var user models.User
    if result := repositories.DB.First(&user, targetID); result.Error != nil {
        if result.Error == gorm.ErrRecordNotFound {
            c.JSON(http.StatusNotFound, gin.H{"error": "Pengguna tidak ditemukan"})
            return
        }
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data"})
        return
    }
    
    // Keamanan tambahan: Pastikan yang dilihat adalah Siswa (kecuali oleh guru)
    if user.Role != "student" && tokenRole != "teacher" {
        c.JSON(http.StatusForbidden, gin.H{"error": "Akses ditolak."})
        return
    }

    c.JSON(http.StatusOK, user)
}

// UpdateStudent: Memperbarui data siswa (siswa hanya bisa update dirinya sendiri)
func UpdateStudent(c *gin.Context) {
    userIDParam := c.Param("id")
    tokenUserID := c.MustGet("userID").(uint)
    tokenRole := c.MustGet("userRole").(string)

    // Konversi ID URL ke uint
    targetID, err := strconv.ParseUint(userIDParam, 10, 32)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "ID tidak valid"})
        return
    }
    
    // Keamanan: Hanya guru ATAU pemilik akun yang boleh update
    if tokenRole != "teacher" && uint(targetID) != tokenUserID {
        c.JSON(http.StatusForbidden, gin.H{"error": "Akses ditolak. Anda hanya dapat memperbarui profil Anda sendiri."})
        return
    }

    var updateReq struct {
        Username *string `json:"username"` // Gunakan pointer agar bisa mengecek apakah field dikirim atau tidak
        Password *string `json:"password"` // Untuk ganti password
    }

    if err := c.ShouldBindJSON(&updateReq); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Input tidak valid"})
        return
    }

    var user models.User
    if repositories.DB.First(&user, targetID).Error != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "Pengguna tidak ditemukan"})
        return
    }

    updates := make(map[string]interface{})

    if updateReq.Username != nil {
        updates["Username"] = *updateReq.Username
    }

    if updateReq.Password != nil {
        // Harus hashing password baru sebelum update!
        hashedPassword, err := utils.HashPassword(*updateReq.Password)
        if err != nil {
            c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memproses password baru"})
            return
        }
        updates["PasswordHash"] = hashedPassword
    }

    if len(updates) > 0 {
        if result := repositories.DB.Model(&user).Updates(updates); result.Error != nil {
            c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memperbarui pengguna"})
            return
        }
    }

    c.JSON(http.StatusOK, gin.H{"message": "Pengguna berhasil diperbarui"})
}

// DeleteStudent: Menghapus data siswa (Hanya untuk Role 'teacher')
func DeleteStudent(c *gin.Context) {
    // Role check di middleware (AuthMiddleware("teacher")) sudah cukup, tapi pengecekan role di handler
    // bisa jadi redundan jika routing sudah benar. Kita pastikan saja:
    
    userIDParam := c.Param("id")
    
    var user models.User
    
    // Pastikan user adalah Siswa sebelum dihapus
    if result := repositories.DB.Where("role = ?", "student").First(&user, userIDParam); result.Error != nil {
        if result.Error == gorm.ErrRecordNotFound {
            c.JSON(http.StatusNotFound, gin.H{"error": "Siswa tidak ditemukan"})
            return
        }
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data"})
        return
    }

    // GORM Soft Delete (jika gorm.Model digunakan, akan mengisi DeletedAt)
    if result := repositories.DB.Delete(&user); result.Error != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menghapus siswa"})
        return
    }

    c.JSON(http.StatusOK, gin.H{"message": "Siswa berhasil dihapus"})
}