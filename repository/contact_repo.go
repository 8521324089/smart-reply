package repository

import (
	"smart-reply/database"
	"smart-reply/model"
)

// GetContactByNumber returns a contact belonging to a user by the contact number.
func GetContactByNumber(userID uint, contactNumber string) (*model.Contact, error) {
	var contact model.Contact
	result := database.DB.Where("user_id = ? AND contact_number = ?", userID, contactNumber).First(&contact)
	if result.Error != nil {
		return nil, result.Error
	}
	return &contact, nil
}

// CreateContact creates a new contact record.
func CreateContact(c *model.Contact) error {
	return database.DB.Create(c).Error
}
