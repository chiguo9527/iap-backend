// handlers/purchase_handler.go
package handlers

import (
	"log"
	"net/http"
	"strconv"
	"surflare-iap-backend/dto"
	"surflare-iap-backend/services"

	"github.com/gin-gonic/gin"
)

type PurchaseHandler struct {
	verificationService *services.VerificationService
}

func NewPurchaseHandler(verificationService *services.VerificationService) *PurchaseHandler {
	return &PurchaseHandler{
		verificationService: verificationService,
	}
}

// VerifyPurchase 验证购买
func (h *PurchaseHandler) VerifyPurchase(c *gin.Context) {
	var req dto.PurchaseVerifyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dto.PurchaseVerifyResponse{
			Success: false,
			Message: "请求参数错误: " + err.Error(),
		})
		return
	}

	// 从 token 中提取 userID（需要实现你的认证逻辑）
	userID := extractUserIDFromToken(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, dto.PurchaseVerifyResponse{
			Success: false,
			Message: "未授权",
		})
		return
	}

	// 验证购买
	verified, err := h.verificationService.VerifyPurchase(&req, userID)
	if err != nil {
		log.Printf("验证购买失败: %v", err)
		c.JSON(http.StatusOK, dto.PurchaseVerifyResponse{
			Success: false,
			Message: "验证失败: " + err.Error(),
		})
		return
	}

	if !verified {
		c.JSON(http.StatusOK, dto.PurchaseVerifyResponse{
			Success: false,
			Message: "验证失败",
		})
		return
	}

	// 消费购买（对于消耗性商品）
	if err := h.verificationService.ConsumePurchase(req.PurchaseID); err != nil {
		log.Printf("消费购买失败: %v", err)
	}

	c.JSON(http.StatusOK, dto.PurchaseVerifyResponse{
		Success: true,
		Message: "验证成功",
		Data: &dto.PurchaseData{
			PurchaseID: req.PurchaseID,
			ProductID:  req.ProductID,
			Verified:   true,
			Consumed:   true,
		},
	})
}

// GetPurchaseRecord 获取购买记录
func (h *PurchaseHandler) GetPurchaseRecord(c *gin.Context) {
	purchaseID := c.Param("purchaseId")

	record, err := h.verificationService.GetPurchaseRecord(purchaseID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"message": "购买记录不存在",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    record,
	})
}

// extractUserIDFromToken 从 token 中提取 userID
func extractUserIDFromToken(c *gin.Context) uint {
	// TODO: 实现 JWT token 解析
	// 这里是示例代码
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		return 0
	}

	// 解析 JWT token 并提取 userID
	// 示例：返回固定值
	userIDStr := c.GetHeader("X-User-ID")
	if userIDStr == "" {
		return 1 // 测试用
	}

	userID, err := strconv.ParseUint(userIDStr, 10, 32)
	if err != nil {
		return 0
	}

	return uint(userID)
}