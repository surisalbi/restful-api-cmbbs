package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/surisalbi/backend-pembelajaran-guru/internal/models"
	"github.com/surisalbi/backend-pembelajaran-guru/internal/repositories"
	"gorm.io/gorm"
)

func ShowReflectionAll(c *gin.Context){
	tokenRole := c.MustGet("userRole").(string)
	var reflections []models.Reflection

	repositories.DB.Find(&reflections)

	if tokenRole != "teacher" {
        c.JSON(http.StatusForbidden, gin.H{"error": "Akses ditolak."})
        return
    }

	c.JSON(http.StatusOK,reflections)
}

func ShowReflectionByOne(c *gin.Context){
	// Ambil ID dari URL (jika dipanggil guru) atau dari token (jika dipanggil siswa)
    paramID := c.Param("id")
    tokenRole := c.MustGet("userRole").(string)

    var reflection models.Reflection
    if result := repositories.DB.First(&reflection, paramID); result.Error != nil {
        if result.Error == gorm.ErrRecordNotFound {
            c.JSON(http.StatusNotFound, gin.H{"error": "Data tidak ditemukan"})
            return
        }
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data"})
        return
    }
    
    // Keamanan tambahan: Pastikan yang dilihat adalah Siswa (kecuali oleh guru)
    if tokenRole != "teacher" {
        c.JSON(http.StatusForbidden, gin.H{"error": "Akses ditolak."})
        return
    }

    c.JSON(http.StatusOK, reflection)
}

func CreateReflection(c *gin.Context) {
	var createReq struct {
		Title		string `json:"title" binding:"required"`
	}

	if err := c.ShouldBindJSON(&createReq); err != nil{
		c.JSON(http.StatusBadRequest, gin.H{"error":"Input tidak valid"})
		return
	}

	reflection := models.Reflection{
		Title: createReq.Title,
	}

	if result := repositories.DB.Create(&reflection); result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error":"Gagal input data"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Data berhasil diinput",
		"data": reflection,
	})
}

func UpdateReflection(c *gin.Context) {
    paramID := c.Param("id")
    tokenRole := c.MustGet("userRole").(string)

    var updateReq struct {
        Title *string `json:"title"` // Gunakan pointer agar bisa mengecek apakah field dikirim atau tidak
    }

    if err := c.ShouldBindJSON(&updateReq); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Input tidak valid"})
        return
    }

    var reflection models.Reflection
    if repositories.DB.First(&reflection, paramID).Error != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "Data tidak ditemukan"})
        return
    }

    updates := make(map[string]interface{})

    if updateReq.Title != nil {
        updates["Title"] = *updateReq.Title
    }


    if len(updates) > 0 {
        if result := repositories.DB.Model(&reflection).Updates(updates); result.Error != nil {
            c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memperbarui data"})
            return
        }
    }

	if tokenRole != "teacher" {
        c.JSON(http.StatusForbidden, gin.H{"error": "Akses ditolak."})
        return
    }

    c.JSON(http.StatusOK, gin.H{
		"message": "Data berhasil diperbarui",
		"data": reflection,
	})
}

func DeleteReflection(c *gin.Context) {
    // Role check di middleware (AuthMiddleware("teacher")) sudah cukup, tapi pengecekan role di handler
    // bisa jadi redundan jika routing sudah benar. Kita pastikan saja:
    
    paramID := c.Param("id")
    
    var reflection models.Reflection
    
    // Pastikan refleksi adalah data sebelum dihapus
    if result := repositories.DB.First(&reflection, paramID); result.Error != nil {
        if result.Error == gorm.ErrRecordNotFound {
            c.JSON(http.StatusNotFound, gin.H{"error": "Data tidak ditemukan"})
            return
        }
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data"})
        return
    }

    // GORM Soft Delete (jika gorm.Model digunakan, akan mengisi DeletedAt)
    if result := repositories.DB.Delete(&reflection); result.Error != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menghapus data"})
        return
    }

    c.JSON(http.StatusOK, gin.H{"message": "Data berhasil dihapus"})
}