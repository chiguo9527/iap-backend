// main.go
package main

import (
	"log"
	"surflare-iap-backend/config"
	"surflare-iap-backend/database"
	"surflare-iap-backend/handlers"
	"surflare-iap-backend/services"

	"github.com/gin-gonic/gin"
)

func main() {
	// 加载配置
	if err := config.LoadConfig("config.yaml"); err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}

	// 初始化数据库
	if err := database.InitDB(&config.AppConfig.Database); err != nil {
		log.Fatalf("初始化数据库失败: %v", err)
	}

	// 初始化服务
	googlePlayService, err := services.NewGooglePlayService(&config.AppConfig.GooglePlay)
	if err != nil {
		log.Printf("初始化 Google Play 服务失败: %v (将仅使用本地签名验证)", err)
		// 继续运行，可以使用本地签名验证作为备用方案
	}

	appStoreService := services.NewAppStoreService(&config.AppConfig.AppStore)

	verificationService := services.NewVerificationService(
		googlePlayService,
		appStoreService,
	)

	// 初始化处理器
	purchaseHandler := handlers.NewPurchaseHandler(verificationService)

	// 设置路由
	router := gin.Default()

	// CORS 中间件
	router.Use(corsMiddleware())

	// API 路由
	api := router.Group("/api")
	{
		purchase := api.Group("/purchase")
		{
			purchase.POST("/verify", purchaseHandler.VerifyPurchase)
			purchase.GET("/:purchaseId", purchaseHandler.GetPurchaseRecord)
		}
	}

	// 健康检查
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "ok",
		})
	})

	// 启动服务器
	port := config.AppConfig.Server.Port
	if port == "" {
		port = "8080"
	}

	log.Printf("服务器启动在端口: %s", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("服务器启动失败: %v", err)
	}
}

func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-User-ID")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}