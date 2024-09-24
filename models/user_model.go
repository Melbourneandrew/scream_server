package models

import (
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
