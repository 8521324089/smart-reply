package model

import "gorm.io/gorm"

type Contact struct {
	gorm.Model
	UserID        uint
	ContactName   string
	ContactNumber string
}
