package model

import (
	"time"

	"gorm.io/gorm"
)

type Message struct {
	gorm.Model
	ID           uint `gorm:"primaryKey"`
	UserID       uint
	ContactPhone string
	Content      string
	Direction    string // "IN" or "OUT"
	CreatedAt    time.Time
}
