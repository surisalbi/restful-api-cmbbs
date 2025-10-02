package models

import (
	"time"

	"gorm.io/gorm"
)

type QuizResult struct {
    gorm.Model
    StudentID       uint      `gorm:"not null" json:"student_id"`
    QuizID          uint      `gorm:"not null" json:"quiz_id"`
    SubmittedAnswer string    `gorm:"type:varchar(255);not null" json:"submitted_answer"`
    IsCorrect       bool      `json:"is_correct"`
    SubmittedAt     time.Time `json:"submitted_at"`

    Student User `gorm:"foreignKey:StudentID"`
    Quiz Quiz `gorm:"foreignKey:QuizID"`
}