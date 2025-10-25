// dto/purchase.go
package dto

type VerificationData struct {
	Source                 string `json:"source"`
	ServerVerificationData string `json:"serverVerificationData"`
	LocalVerificationData  string `json:"localVerificationData"`
}

type PurchaseVerifyRequest struct {
	ProductID        string            `json:"productId" binding:"required"`
	PurchaseID       string            `json:"purchaseId"`
	OrderID          string            `json:"orderId" binding:"required"`
	Platform         string            `json:"platform" binding:"required"`
	TransactionDate  string            `json:"transactionDate"`
	VerificationData *VerificationData `json:"verificationData" binding:"required"`

	// Android 特定字段
	PurchaseToken string `json:"purchaseToken"`
	PackageName   string `json:"packageName"`
	Signature     string `json:"signature"`
	OriginalJson  string `json:"originalJson"`

	// iOS 特定字段
	TransactionIdentifier string `json:"transactionIdentifier"`
}

type PurchaseData struct {
	PurchaseID string `json:"purchaseId"`
	ProductID  string `json:"productId"`
	Verified   bool   `json:"verified"`
	Consumed   bool   `json:"consumed"`
}

type PurchaseVerifyResponse struct {
	Success bool          `json:"success"`
	Message string        `json:"message"`
	Data    *PurchaseData `json:"data,omitempty"`
}