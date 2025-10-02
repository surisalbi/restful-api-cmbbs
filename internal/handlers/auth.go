package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/surisalbi/backend-pembelajaran-guru/internal/models"
	"github.com/surisalbi/backend-pembelajaran-guru/internal/repositories"
	"github.com/surisalbi/backend-pembelajaran-guru/pkg/utils"
)

func LoginAll(c *gin.Context) {
    var loginReq struct {
        Username string `json:"username" binding:"required"`
        Password string `json:"password" binding:"required"`
    }

    if err := c.ShouldBindJSON(&loginReq); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Input tidak valid"})
        return
    }

    var user models.User
    repositories.DB.Where("username = ?", loginReq.Username).First(&user)
    if user.ID == 0 {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "Username atau Password salah"})
        return
    }

    if user.Role != "teacher" && user.Role != "student" {
        c.JSON(http.StatusForbidden, gin.H{"error": "Akses ditolak, hanya untuk Guru dan Siswa"})
        return
    }

    if !utils.CheckPasswordHash(loginReq.Password, user.PasswordHash) {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "Username atau Password salah"})
        return
    }

    token, err := utils.GenerateJWT(user.ID, user.Role)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membuat token"})
        return
    }

    c.JSON(http.StatusOK, gin.H{"message": "Login Berhasil", "token": token})
}

func LoginTeacher(c *gin.Context) {
    var loginReq struct {
        Username string `json:"username" binding:"required"`
        Password string `json:"password" binding:"required"`
    }

    if err := c.ShouldBindJSON(&loginReq); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Input tidak valid"})
        return
    }

    var user models.User
    repositories.DB.Where("username = ?", loginReq.Username).First(&user)
    if user.ID == 0 {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "Username atau Password salah"})
        return
    }

    if user.Role != "teacher" {
        c.JSON(http.StatusForbidden, gin.H{"error": "Akses ditolak, hanya untuk Guru"})
        return
    }

    if !utils.CheckPasswordHash(loginReq.Password, user.PasswordHash) {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "Username atau Password salah"})
        return
    }

    token, err := utils.GenerateJWT(user.ID, user.Role)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membuat token"})
        return
    }

    c.JSON(http.StatusOK, gin.H{"message": "Login Berhasil", "token": token})
}

func LoginStudent(c *gin.Context) {
    var loginReq struct {
        Username string `json:"username" binding:"required"`
        Password string `json:"password" binding:"required"`
    }

    if err := c.ShouldBindJSON(&loginReq); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Input tidak valid"})
        return
    }

    var user models.User
    repositories.DB.Where("username = ?", loginReq.Username).First(&user)
    if user.ID == 0 {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "Username atau Password salah"})
        return
    }

    if user.Role != "student" {
        c.JSON(http.StatusForbidden, gin.H{"error": "Akses ditolak, hanya untuk Siswa"})
        return
    }

    if !utils.CheckPasswordHash(loginReq.Password, user.PasswordHash) {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "Username atau Password salah"})
        return
    }

    token, err := utils.GenerateJWT(user.ID, user.Role)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membuat token"})
        return
    }

    c.JSON(http.StatusOK, gin.H{"message": "Login Berhasil", "token": token})
}