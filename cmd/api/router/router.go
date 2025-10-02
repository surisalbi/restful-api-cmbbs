package router

import (
	"github.com/gin-gonic/gin"
	"github.com/surisalbi/backend-pembelajaran-guru/internal/handlers"
	"github.com/surisalbi/backend-pembelajaran-guru/internal/middleware"
)

func SetupRouter(r *gin.Engine){
	// ------------------------------------
	// --- A. Endpoint Publik (Auth) ---
	// ------------------------------------
	r.POST("/api/v1/auth/login", handlers.LoginAll)
	r.POST("/api/v1/auth/login/teacher", handlers.LoginTeacher)
	r.POST("/api/v1/auth/login/student", handlers.LoginStudent) 

	v1 := r.Group("/api/v1")
	{
		// ------------------------------------
		// --- B. Grup Guru (Teacher Only) ---
		// ------------------------------------
		teacher := v1.Group("/teacher")
		teacher.Use(middleware.AuthMiddleware("teacher")) 
		{
			// Pelajaran & Kuis
			teacher.POST("/lessons", handlers.CreateLesson)
			teacher.POST("/quizzes", handlers.CreateQuiz)
            
            // CRUD Siswa (Guru mengelola akun siswa lain)
            teacher.GET("/students", handlers.GetAllStudents) 
			teacher.GET("/students/:id", handlers.GetStudentProfile) // Guru melihat profil siswa spesifik
            teacher.POST("/students", handlers.CreateStudentByTeacher) // Di input oleh guru
			teacher.PUT("/students/:id", handlers.UpdateStudent)      // Guru mengedit data siswa
			teacher.DELETE("/students/:id", handlers.DeleteStudent)

			// CRUD Data Refleksi
			teacher.GET("/reflections", handlers.ShowReflectionAll)
			teacher.GET("/reflections/:id", handlers.ShowReflectionByOne)
			teacher.POST("/reflections", handlers.CreateReflection)
			teacher.PUT("/reflections/:id", handlers.UpdateReflection)
			teacher.DELETE("/reflections/:id", handlers.DeleteReflection)
		}

		// ------------------------------------
		// --- C. Grup Umum (Teacher & Student) ---
		// ------------------------------------
		shared := v1.Group("/shared")
		shared.Use(middleware.AuthMiddleware("teacher", "student")) 
		{
			// Akses Pelajaran & Kuis
			shared.GET("/lessons", handlers.GetLessonList)              
			shared.GET("/lessons/:lesson_id", handlers.GetLessonDetail) 
			shared.POST("/quizzes/submit", handlers.SubmitQuiz)         

            // Profil Pengguna (Siswa/Guru melihat/mengedit data diri)
            // Endpoint ini akan menggunakan ID dari JWT
            shared.GET("/profile", handlers.GetStudentProfile)   // Siswa/Guru melihat profil mereka sendiri
            shared.PUT("/profile", handlers.UpdateStudent)       // Siswa/Guru mengedit data diri mereka sendiri (Handler harus menangani ID dari token)
		}
	}
}