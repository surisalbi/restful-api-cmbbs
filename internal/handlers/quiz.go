package handlers

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/surisalbi/backend-pembelajaran-guru/internal/models"
	"github.com/surisalbi/backend-pembelajaran-guru/internal/repositories"
)

// CreateQuiz: Langkah 3
func CreateQuiz(c *gin.Context) {
    teacherID := c.MustGet("userID").(uint) 
    
    var quizReq struct {
        LessonID      uint   `json:"lesson_id" binding:"required"`
        Question      string `json:"question" binding:"required"`
        CorrectAnswer string `json:"correct_answer" binding:"required"`
    }

    if c.ShouldBindJSON(&quizReq) != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Input tidak valid"})
        return
    }

    // Validasi kepemilikan pelajaran (Keamanan!)
    var lesson models.Lesson
    repositories.DB.First(&lesson, quizReq.LessonID)
    if lesson.ID == 0 || lesson.TeacherID != teacherID {
        c.JSON(http.StatusForbidden, gin.H{"error": "Pelajaran tidak ditemukan atau bukan milik Anda"})
        return
    }

    quiz := models.Quiz{
        LessonID:      quizReq.LessonID,
        Question:      quizReq.Question,
        CorrectAnswer: quizReq.CorrectAnswer,
    }

    if result := repositories.DB.Create(&quiz); result.Error != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan kuis"})
        return
    }

    c.JSON(http.StatusCreated, gin.H{"message": "Kuis berhasil dibuat", "quiz_id": quiz.ID})
}

// SubmitQuiz: Langkah 5
func SubmitQuiz(c *gin.Context) {
    studentID := c.MustGet("userID").(uint) 
    
    // Pastikan hanya siswa yang bisa submit kuis
    if c.MustGet("userRole").(string) != "student" {
        c.JSON(http.StatusForbidden, gin.H{"error": "Hanya siswa yang dapat mengerjakan kuis"})
        return
    }

    var submissionReq struct {
        QuizID          uint   `json:"quiz_id" binding:"required"`
        SubmittedAnswer string `json:"submitted_answer" binding:"required"`
    }

    if c.ShouldBindJSON(&submissionReq) != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Input tidak valid"})
        return
    }

    var quiz models.Quiz
    repositories.DB.First(&quiz, submissionReq.QuizID)
    if quiz.ID == 0 {
        c.JSON(http.StatusNotFound, gin.H{"error": "Kuis tidak ditemukan"})
        return
    }

    // Cek Jawaban (menggunakan strings.EqualFold untuk case-insensitivity)
    isCorrect := strings.EqualFold(quiz.CorrectAnswer, submissionReq.SubmittedAnswer)

    // Simpan Hasil Kuis
    result := models.QuizResult{
        StudentID:       studentID,
        QuizID:          submissionReq.QuizID,
        SubmittedAnswer: submissionReq.SubmittedAnswer,
        IsCorrect:       isCorrect,
        SubmittedAt: time.Now(),
    }

    if saveResult := repositories.DB.Create(&result); saveResult.Error != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan hasil kuis"})
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "message": "Kuis berhasil dikerjakan",
        "is_correct": isCorrect,
    })
}