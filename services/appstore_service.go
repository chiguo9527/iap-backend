// services/appstore_service.go
package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"surflare-iap-backend/config"
	"surflare-iap-backend/dto"
)

type AppStoreService struct {
	config *config.AppStoreConfig
	client *http.Client
}

type AppleReceiptRequest struct {
	ReceiptData            string `json:"receipt-data"`
	Password               string `json:"password"`
	ExcludeOldTransactions bool   `json:"exclude-old-transactions"`
}

type AppleReceiptResponse struct {
	Status  int                    `json:"status"`
	Receipt map[string]interface{} `json:"receipt"`
	InApp   []AppleTransaction     `json:"in_app"`
}

type AppleTransaction struct {
	TransactionID string `json:"transaction_id"`
	ProductID     string `json:"product_id"`
	PurchaseDate  string `json:"purchase_date"`
	Quantity      string `json:"quantity"`
}

func NewAppStoreService(cfg *config.AppStoreConfig) *AppStoreService {
	return &AppStoreService{
		config: cfg,
		client: &http.Client{},
	}
}

// Verify 验证 App Store 购买
func (s *AppStoreService) Verify(req *dto.PurchaseVerifyRequest) (bool, error) {
	receiptData := req.VerificationData.ServerVerificationData

	// 先尝试生产环境
	response, err := s.verifyReceipt(receiptData, s.config.ProductionURL)
	if err != nil {
		return false, err
	}

	// 如果是沙盒收据(21007)，重定向到沙盒环境
	if response.Status == 21007 {
		log.Println("检测到沙盒收据，切换到沙盒环境验证")
		response, err = s.verifyReceipt(receiptData, s.config.SandboxURL)
		if err != nil {
			return false, err
		}
	}

	// status = 0 表示验证成功
	if response.Status != 0 {
		return false, fmt.Errorf("App Store 验证失败, status: %d", response.Status)
	}

	// 提取交易信息
	if len(response.InApp) > 0 {
		transaction := response.InApp[0]

		log.Printf("交易ID: %s, 商品ID: %s", transaction.TransactionID, transaction.ProductID)

		if transaction.ProductID != req.ProductID {
			return false, fmt.Errorf("商品ID不匹配: 期望 %s, 实际 %s",
				req.ProductID, transaction.ProductID)
		}

		log.Printf("App Store 验证成功: %s", req.PurchaseID)
		return true, nil
	}

	return false, fmt.Errorf("收据中没有交易信息")
}

func (s *AppStoreService) verifyReceipt(receiptData, verifyURL string) (*AppleReceiptResponse, error) {
	requestBody := AppleReceiptRequest{
		ReceiptData:            receiptData,
		Password:               s.config.SharedSecret,
		ExcludeOldTransactions: true,
	}

	jsonData, err := json.Marshal(requestBody)
	if err != nil {
		return nil, fmt.Errorf("序列化请求失败: %w", err)
	}

	resp, err := s.client.Post(verifyURL, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("请求失败: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %w", err)
	}

	var response AppleReceiptResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}

	return &response, nil
}