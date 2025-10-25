// services/verification_service.go
package services

import (
	"fmt"
	"log"
	"time"
	"surflare-iap-backend/database"
	"surflare-iap-backend/dto"
	"surflare-iap-backend/models"
)

type VerificationService struct {
	googlePlayService *GooglePlayService
	appStoreService   *AppStoreService
}

func NewVerificationService(
	googlePlay *GooglePlayService,
	appStore *AppStoreService,
) *VerificationService {
	return &VerificationService{
		googlePlayService: googlePlay,
		appStoreService:   appStore,
	}
}

// VerifyPurchase 验证购买
func (s *VerificationService) VerifyPurchase(req *dto.PurchaseVerifyRequest, userID uint) (bool, error) {
	db := database.GetDB()

	// 检查是否已验证过
	var existingRecord models.PurchaseRecord
	result := db.Where("purchase_id = ?", req.PurchaseID).First(&existingRecord)
	if result.Error == nil {
		log.Printf("购买已验证过: %s", req.PurchaseID)
		return false, fmt.Errorf("购买已验证过")
	}

	// 根据平台调用不同的验证逻辑
	var verified bool
	var err error

	switch req.Platform {
	case "android":
		verified, err = s.googlePlayService.Verify(req)
	case "ios":
		verified, err = s.appStoreService.Verify(req)
	default:
		return false, fmt.Errorf("不支持的平台: %s", req.Platform)
	}

	if err != nil {
		log.Printf("验证失败: %v", err)
	}

	// 保存购买记录
	if err := s.savePurchaseRecord(req, userID, verified); err != nil {
		log.Printf("保存购买记录失败: %v", err)
	}

	return verified, err
}

// savePurchaseRecord 保存购买记录
func (s *VerificationService) savePurchaseRecord(req *dto.PurchaseVerifyRequest, userID uint, verified bool) error {
	db := database.GetDB()

	now := time.Now()
	record := models.PurchaseRecord{
		PurchaseID:   req.PurchaseID,
		OrderID:      req.OrderID,
		ProductID:    req.ProductID,
		Platform:     req.Platform,
		UserID:       userID,
		ReceiptData:  req.VerificationData.ServerVerificationData,
		Verified:     verified,
		PurchaseTime: &now,
	}

	if req.Platform == "android" {
		record.PlatformOrderID = req.OriginalJson
		record.PurchaseToken = req.PurchaseToken
	} else if req.Platform == "ios" {
		record.PlatformOrderID = req.TransactionIdentifier
	}

	if verified {
		record.VerifiedAt = &now
	}

	return db.Create(&record).Error
}

// ConsumePurchase 消费购买
func (s *VerificationService) ConsumePurchase(purchaseID string) error {
	db := database.GetDB()

	return db.Model(&models.PurchaseRecord{}).
		Where("purchase_id = ?", purchaseID).
		Update("consumed", true).Error
}

// GetPurchaseRecord 获取购买记录
func (s *VerificationService) GetPurchaseRecord(purchaseID string) (*models.PurchaseRecord, error) {
	db := database.GetDB()

	var record models.PurchaseRecord
	if err := db.Where("purchase_id = ?", purchaseID).First(&record).Error; err != nil {
		return nil, err
	}

	return &record, nil
}