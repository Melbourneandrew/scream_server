package models

import (
	"log"
	"time"

	"fmt"

	"gorm.io/gorm"
)

type ChatMessage struct {
	gorm.Model
	UserID             uint   `gorm:"not null"` // Foreign key to User
	Message            string `gorm:"type:text;not null"`
	IsUserMessage      bool   `gorm:"not null"`
	Timestamp          int64  `gorm:"autoCreateTime"`
	PromptTokenCount   int    `gorm:"default:0"`
	ResponseTokenCount int    `gorm:"default:0"`
}

func SaveChatMessageToDB(userID uint, message string, isUserMessage bool, responseTokenCount int, promptTokenCount int) {
	chatMessage := ChatMessage{
		UserID:             userID,
		Message:            message,
		IsUserMessage:      isUserMessage,
		Timestamp:          time.Now().Unix(),
		PromptTokenCount:   promptTokenCount,
		ResponseTokenCount: responseTokenCount,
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

func GetChatHistorySince(userID uint, since time.Time) (string, error) {
	var messages []ChatMessage
	if err := DB.Where("user_id = ? AND created_at > ?", userID, since).Order("created_at asc").Find(&messages).Error; err != nil {
		return "", err
	}

	var chatHistory string
	for _, msg := range messages {
		sender := "User"
		if !msg.IsUserMessage {
			sender = "AI"
		}
		chatHistory += fmt.Sprintf("%s: %s\n", sender, msg.Message)
	}

	return chatHistory, nil
}

func GetTotalMessageCount() (int64, error) {
	var count int64
	result := DB.Model(&ChatMessage{}).Count(&count)
	return count, result.Error
}
