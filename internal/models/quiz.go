package models

import "gorm.io/gorm"

type Quiz struct {
    gorm.Model
    LessonID      uint   `gorm:"not null" json:"lesson_id"`
    Question      string `gorm:"type:text;not null" json:"question"`
    CorrectAnswer string `gorm:"type:varchar(255);not null" json:"-"` 
    Lesson        Lesson `gorm:"foreignKey:LessonID"`
}