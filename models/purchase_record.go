// models/purchase_record.go
package models

import (
	"time"
	"gorm.io/gorm"
)

type PurchaseRecord struct {
	ID                   uint           `gorm:"primaryKey" json:"id"`
	PurchaseID           string         `gorm:"uniqueIndex;not null" json:"purchase_id"`
	OrderID              string         `gorm:"not null" json:"order_id"`
	ProductID            string         `gorm:"not null" json:"product_id"`
	Platform             string         `gorm:"not null" json:"platform"` // android / ios
	UserID               uint           `gorm:"not null" json:"user_id"`
	ReceiptData          string         `gorm:"type:text" json:"receipt_data"`
	PlatformOrderID      string         `gorm:"type:text" json:"platform_order_id"`
	PurchaseToken        string         `json:"purchase_token"`
	Verified             bool           `gorm:"default:false" json:"verified"`
	Consumed             bool           `gorm:"default:false" json:"consumed"`
	VerificationResponse string         `gorm:"type:text" json:"verification_response"`
	PurchaseTime         *time.Time     `json:"purchase_time"`
	VerifiedAt           *time.Time     `json:"verified_at"`
	CreatedAt            time.Time      `json:"created_at"`
	UpdatedAt            time.Time      `json:"updated_at"`
	DeletedAt            gorm.DeletedAt `gorm:"index" json:"-"`
}

func (PurchaseRecord) TableName() string {
	return "purchase_records"
}
