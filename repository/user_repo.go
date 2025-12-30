package repository

import (
	"smart-reply/database"
	"smart-reply/model"
)

func GetUserByPhone(phone string) (*model.User, error) {
	var user model.User
	result := database.DB.Where("phone_number = ?", phone).First(&user)
	if result.Error != nil {
		return nil, result.Error
	}
	return &user, nil
}

func CreateUser(user *model.User) error {
	result := database.DB.Create(user)
	return result.Error
}
