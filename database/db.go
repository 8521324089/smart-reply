package database

import (
	"fmt"
	"log"
	"smart-reply/config"
	"smart-reply/model"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDB() error {
	host := config.GetEnv("POSTGRES_HOST", "localhost")
	port := config.GetEnv("POSTGRES_PORT", "5432")
	user := config.GetEnv("POSTGRES_USER", "postgres")
	password := config.GetEnv("POSTGRES_PASSWORD", "root")
	dbname := config.GetEnv("POSTGRES_DB", "smartreply")

	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=Asia/Kolkata",
		host, user, password, dbname, port,
	)

	var err error
	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Println("Failed to connect database:", err)
		return err
	}

	DB.AutoMigrate(&model.User{}, &model.Contact{}, &model.Message{})
	log.Println("✅ Database connected")

	return nil
}
