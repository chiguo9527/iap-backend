// utils/security.go
package utils

import (
	"crypto"
	"crypto/rsa"
	"crypto/sha1"
	"crypto/x509"
	"encoding/base64"
	"fmt"
)

// VerifyPurchase 验证 Google Play 购买签名
func VerifyPurchase(base64PublicKey, signedData, signature string) (bool, error) {
	// 解码公钥
	decodedKey, err := base64.StdEncoding.DecodeString(base64PublicKey)
	if err != nil {
		return false, fmt.Errorf("解码公钥失败: %w", err)
	}

	// 解析公钥
	pubKey, err := x509.ParsePKIXPublicKey(decodedKey)
	if err != nil {
		return false, fmt.Errorf("解析公钥失败: %w", err)
	}

	rsaPublicKey, ok := pubKey.(*rsa.PublicKey)
	if !ok {
		return false, fmt.Errorf("公钥类型错误")
	}

	// 计算签名数据的哈希
	hashed := sha1.Sum([]byte(signedData))

	// 解码签名
	decodedSignature, err := base64.StdEncoding.DecodeString(signature)
	if err != nil {
		return false, fmt.Errorf("解码签名失败: %w", err)
	}

	// 验证签名
	err = rsa.VerifyPKCS1v15(rsaPublicKey, crypto.SHA1, hashed[:], decodedSignature)
	if err != nil {
		return false, nil
	}

	return true, nil
}