package models

import (
	"log"
	"time"

	"gorm.io/gorm"
)

type ChatMessage struct {
	gorm.Model
	UserID        uint   `gorm:"not null"` // Foreign key to User
	Message       string `gorm:"type:text;not null"`
	IsUserMessage bool   `gorm:"not null"`
	Timestamp     int64  `gorm:"autoCreateTime"`
}

func SaveChatMessageToDB(userID uint, message string, isUserMessage bool) {
	chatMessage := ChatMessage{
		UserID:        userID,
		Message:       message,
		IsUserMessage: isUserMessage,
		Timestamp:     time.Now().Unix(),
	}

	if err := DB.Create(&chatMessage).Error; err != nil {
		log.Println("Failed to save chat message:", err)
	}
}

func GetAllMessagesByUser(userID uint) ([]ChatMessage, error) {
	var messages []ChatMessage
	if err := DB.Where("user_id = ?", userID).Order("timestamp asc").Find(&messages).Error; err != nil {
		return nil, err
	}
	return messages, nil
}
