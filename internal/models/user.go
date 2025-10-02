package models

import (
	"gorm.io/gorm"
)

type User struct {
    gorm.Model 
    Name            string `gorm:"type:varchar(100);not null" json:"name"`
    Username        string `gorm:"type:varchar(100);uniqueIndex;not null" json:"username"`
    PasswordHash    string `gorm:"type:varchar(255);not null" json:"-"`
    Role            string `gorm:"type:enum('teacher','student');not null" json:"role"`
}