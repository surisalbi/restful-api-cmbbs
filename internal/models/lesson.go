package models

import "gorm.io/gorm"

type Lesson struct {
    gorm.Model
    TeacherID uint   `gorm:"not null" json:"teacher_id"`
    Title     string `gorm:"type:varchar(255);not null" json:"title"`
    Content   string `gorm:"type:text" json:"content"`
    Teacher   User   `gorm:"foreignKey:TeacherID"`
}