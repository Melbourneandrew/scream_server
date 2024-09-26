package models

import (
	"encoding/json"
	"time"

	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	Username string `gorm:"unique" json:"username"`
	Password string `json:"-"` // Exclude password from JSON
}

type UserProfile struct {
	gorm.Model
	UserID     uint      `json:"user_id"`
	Name       string    `json:"name"`
	Interests  string    `json:"interests"`
	Goals      string    `json:"goals"`
	Events     string    `json:"events"`
	LastUpdate time.Time `json:"last_update"`
}

func GetAllUsers() ([]User, error) {
	var users []User
	result := DB.Find(&users)
	return users, result.Error
}

func GetUserProfile(userID uint) (UserProfile, error) {
	var profile UserProfile
	result := DB.Where("user_id = ?", userID).First(&profile)
	return profile, result.Error
}
func UpdateUserProfile(profile *UserProfile) error {
	result := DB.Save(profile)
	return result.Error
}

func GetTotalUserCount() (int64, error) {
	var count int64
	result := DB.Model(&User{}).Count(&count)
	return count, result.Error
}

func GetActiveUserCount(since time.Time) (int64, error) {
	var count int64
	result := DB.Model(&ChatMessage{}).
		Select("COUNT(DISTINCT user_id)").
		Where("created_at > ?", since).
		Count(&count)
	return count, result.Error
}

func GetUserMessageCount(userID uint) (int64, error) {
	var count int64
	result := DB.Model(&ChatMessage{}).
		Where("user_id = ?", userID).
		Count(&count)
	return count, result.Error
}

func (up UserProfile) ToPromptString() string {
	profileMap := map[string]string{
		"name":      up.Name,
		"interests": up.Interests,
		"goals":     up.Goals,
		"events":    up.Events,
	}

	jsonBytes, err := json.Marshal(profileMap)
	if err != nil {
		// If there's an error, return an empty JSON object
		return "{}"
	}

	return string(jsonBytes)
}
