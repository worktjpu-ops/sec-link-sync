package crypto

import (
	"testing"
)

func TestHMACSigner(t *testing.T) {
	signer := NewHMACSigner()
	secret := "test-secret"
	data := []byte("test-data")

	signature := signer.Sign(data, secret)
	if signature == "" {
		t.Fatal("Expected non-empty signature")
	}

	if !signer.Verify(data, signature, secret) {
		t.Fatal("Signature verification failed")
	}

	// 测试错误签名
	if signer.Verify(data, "invalid-signature", secret) {
		t.Fatal("Expected signature verification to fail")
	}

	// 测试错误密钥
	if signer.Verify(data, signature, "wrong-secret") {
		t.Fatal("Expected signature verification to fail with wrong secret")
	}
}

func TestGenerateSignatureData(t *testing.T) {
	timestamp := int64(1234567890)
	nonce := "test-nonce"
	body := []byte(`{"test":"data"}`)

	result := GenerateSignatureData(timestamp, nonce, body)
	expected := "1234567890test-nonce{\"test\":\"data\"}"

	if string(result) != expected {
		t.Fatalf("Expected %s, got %s", expected, string(result))
	}
}
