package crypto

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
)

// Signer 签名器接口
type Signer interface {
	Sign(data []byte, secretKey string) string
	Verify(data []byte, signature string, secretKey string) bool
}

// HMACSigner HMAC-SHA256签名器
type HMACSigner struct{}

// NewHMACSigner 创建新的HMAC签名器
func NewHMACSigner() *HMACSigner {
	return &HMACSigner{}
}

// Sign 生成签名
func (h *HMACSigner) Sign(data []byte, secretKey string) string {
	mac := hmac.New(sha256.New, []byte(secretKey))
	mac.Write(data)
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

// Verify 验证签名
func (h *HMACSigner) Verify(data []byte, signature string, secretKey string) bool {
	expected := h.Sign(data, secretKey)
	return hmac.Equal([]byte(expected), []byte(signature))
}

// GenerateSignatureData 生成签名数据
func GenerateSignatureData(timestamp int64, nonce string, body []byte) []byte {
	data := fmt.Sprintf("%d%s%s", timestamp, nonce, string(body))
	return []byte(data)
}
