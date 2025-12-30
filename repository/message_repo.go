package repository

import (
	"smart-reply/database"
	"smart-reply/model"
)

func SaveMessage(msg *model.Message) error {
	db := database.DB

	// Save message
	if err := db.Create(msg).Error; err != nil {
		return err
	}

	// Keep only last 50 messages per contact
	var ids []uint
	db.Model(&model.Message{}).
		Where("user_id = ? AND contact_phone = ?", msg.UserID, msg.ContactPhone).
		Order("created_at desc").
		Offset(50).
		Pluck("id", &ids)

	if len(ids) > 0 {
		db.Delete(&model.Message{}, ids)
	}

	return nil
}

func GetRecentMessages(userID uint, contactNumber string, limit int) ([]model.Message, error) {
	var messages []model.Message
	// Fetch the latest `limit` messages ordered by created_at desc, then reverse
	// so callers receive messages in chronological order (oldest -> newest).
	err := database.DB.Where("user_id = ? AND contact_phone = ?", userID, contactNumber).
		Order("created_at desc").Limit(limit).Find(&messages).Error
	if err != nil {
		return messages, err
	}

	// reverse slice to chronological order
	for i, j := 0, len(messages)-1; i < j; i, j = i+1, j-1 {
		messages[i], messages[j] = messages[j], messages[i]
	}

	return messages, nil
}
