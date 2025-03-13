package models

import (
	"gorm.io/gorm"
)

type SubscriptionPayment struct {
	gorm.Model
	UserID uint    `gorm:"not null" json:"user_id"`
	Amount float64 `gorm:"not null" json:"amount"`
	Status string  `gorm:"not null" json:"status"`
	// Add other fields as needed, like payment method, status, etc.
}

func GetMostRecentSubscriptionPayment(userID uint) (*SubscriptionPayment, error) {
	var payment SubscriptionPayment
	err := DB.Where("user_id = ?", userID).Order("created_at desc").First(&payment).Error
	if err != nil {
		return nil, err
	}
	return &payment, nil
}

func UpdateSubscriptionPaymentStatus(paymentID uint, status string) error {
	err := DB.Model(&SubscriptionPayment{}).Where("id = ?", paymentID).Update("status", status).Error
	return err
}

func CreateSubscriptionPayment(userID uint, amount float64) error {
	payment := SubscriptionPayment{
		UserID: userID,
		Amount: amount,
		// Set other fields as needed
	}
	err := DB.Create(&payment).Error
	return err
}

func GetSubscriptionPayments(userID uint) ([]SubscriptionPayment, error) {
	var payments []SubscriptionPayment
	err := DB.Where("user_id = ?", userID).Find(&payments).Error
	return payments, err
}

func GetSubscriptionPaymentByID(paymentID uint) (*SubscriptionPayment, error) {
	var payment SubscriptionPayment
	err := DB.Where("id = ?", paymentID).First(&payment).Error
	return &payment, err
}
