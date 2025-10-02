package models

import "gorm.io/gorm"

type Reflection struct {
	gorm.Model
	Title		string `gorm:"type:varchar(255);not null" json:"title"`
}