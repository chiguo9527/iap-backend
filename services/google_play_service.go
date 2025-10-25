// services/google_play_service.go
package services

import (
	"context"
	"fmt"
	"log"
	"surflare-iap-backend/config"
	"surflare-iap-backend/dto"
	"surflare-iap-backend/utils"

	"google.golang.org/api/androidpublisher/v3"
	"google.golang.org/api/option"
)

type GooglePlayService struct {
	client *androidpublisher.Service
	config *config.GooglePlayConfig
}

func NewGooglePlayService(cfg *config.GooglePlayConfig) (*GooglePlayService, error) {
	ctx := context.Background()

	// 使用服务账号密钥文件
	client, err := androidpublisher.NewService(ctx,
		option.WithCredentialsFile(cfg.ServiceAccountKeyPath),
	)

	if err != nil {
		return nil, fmt.Errorf("创建 Google Play 客户端失败: %w", err)
	}

	return &GooglePlayService{
		client: client,
		config: cfg,
	}, nil
}

// Verify 验证 Google Play 购买
func (s *GooglePlayService) Verify(req *dto.PurchaseVerifyRequest) (bool, error) {
	// 方式1: 使用 Google Play Developer API（推荐）
	verified, err := s.verifyWithAPI(req)
	if err == nil && verified {
		return true, nil
	}

	log.Printf("API 验证失败: %v，尝试本地签名验证", err)

	// 方式2: 本地签名验证（备用）
	return s.verifySignatureLocally(req)
}

func (s *GooglePlayService) verifyWithAPI(req *dto.PurchaseVerifyRequest) (bool, error) {
	packageName := req.PackageName
	if packageName == "" {
		packageName = s.config.PackageName
	}

	// 查询购买信息
	purchase, err := s.client.Purchases.Products.Get(
		packageName,
		req.ProductID,
		req.PurchaseToken,
	).Do()

	if err != nil {
		return false, fmt.Errorf("查询购买失败: %w", err)
	}

	// 验证购买状态
	// purchaseState: 0 = 已购买, 1 = 已取消
	if purchase.PurchaseState != 0 {
		return false, fmt.Errorf("购买状态无效: %d", purchase.PurchaseState)
	}

	log.Printf("Google Play 验证成功: %s", req.PurchaseID)

	// 确认购买（acknowledge）
	if purchase.AcknowledgementState != 1 {
		err = s.client.Purchases.Products.Acknowledge(
			packageName,
			req.ProductID,
			req.PurchaseToken,
			&androidpublisher.ProductPurchasesAcknowledgeRequest{},
		).Do()

		if err != nil {
			log.Printf("确认购买失败: %v", err)
		} else {
			log.Printf("已确认购买: %s", req.PurchaseID)
		}
	}

	return true, nil
}

func (s *GooglePlayService) verifySignatureLocally(req *dto.PurchaseVerifyRequest) (bool, error) {
	if req.OriginalJson == "" || req.Signature == "" {
		return false, fmt.Errorf("缺少签名数据")
	}

	// 从配置获取公钥
	publicKey := s.config.PublicKey
	if publicKey == "" {
		return false, fmt.Errorf("未配置 Google Play 公钥")
	}

	valid, err := utils.VerifyPurchase(publicKey, req.OriginalJson, req.Signature)
	if err != nil {
		return false, fmt.Errorf("签名验证失败: %w", err)
	}

	if valid {
		log.Printf("本地签名验证成功: %s", req.PurchaseID)
	}

	return valid, nil
}