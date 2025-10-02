package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/surisalbi/backend-pembelajaran-guru/internal/models"
	"github.com/surisalbi/backend-pembelajaran-guru/internal/repositories"
)

// CreateLesson: Langkah 2
func CreateLesson(c *gin.Context) {
    teacherID := c.MustGet("userID").(uint)

    var lessonReq struct {
        Title   string `json:"title" binding:"required"`
        Content string `json:"content" binding:"required"`
    }

    if c.ShouldBindJSON(&lessonReq) != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Input tidak valid"})
        return
    }

    lesson := models.Lesson{
        TeacherID: teacherID,
        Title: lessonReq.Title,
        Content: lessonReq.Content,
    }

    if result := repositories.DB.Create(&lesson); result.Error != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan pelajaran"})
        return
    }

    c.JSON(http.StatusCreated, gin.H{"message": "Pelajaran berhasil dibuat", "lesson_id": lesson.ID})
}

// GetLessonList: Bagian dari Langkah 4
func GetLessonList(c *gin.Context) {
    var lessons []models.Lesson
    repositories.DB.Find(&lessons)
    c.JSON(http.StatusOK, lessons)
}

// GetLessonDetail: Bagian dari Langkah 4
func GetLessonDetail(c *gin.Context) {
    lessonID := c.Param("lesson_id")
    var lesson models.Lesson
    
    // Ambil pelajaran dan kuis terkait
    if result := repositories.DB.Preload("Quiz").First(&lesson, lessonID); result.Error != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "Pelajaran tidak ditemukan"})
        return
    }

    c.JSON(http.StatusOK, lesson)
}