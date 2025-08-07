package models

import (
	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	Name  string `gorm:"uniqueIndex"`
	Email string `gorm:"unique"`
}
