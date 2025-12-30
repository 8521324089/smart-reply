package model

import "gorm.io/gorm"

type User struct {
	gorm.Model
	PhoneNumber string `gorm:"unique;not null"`
	Name        string
}
