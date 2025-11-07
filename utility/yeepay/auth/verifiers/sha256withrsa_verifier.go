package verifiers

import (
	"context"
	"crypto"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"strings"
)

// SHA256WithRSAVerifier SHA256WithRSA 数字签名验证器
type SHA256WithRSAVerifier struct {
	PrivateKey *rsa.PrivateKey
}

func (verifier *SHA256WithRSAVerifier) GetSerial(_ context.Context) (serial string, err error) {
	//TODO implement me
	panic("implement me")
}

// Verify 对数字签名信息进行验证
func (verifier *SHA256WithRSAVerifier) Verify(ctx context.Context, serial, message, signature string) error {
	err := checkParameter(ctx, message, signature)
	if err != nil {
		return err
	}
	if verifier.PrivateKey == nil {
		return fmt.Errorf("verifier has no validator")
	}
	sigBytes, err := base64.StdEncoding.DecodeString(signature)
	if err != nil {
		return fmt.Errorf("verify failed: signature not base64 encoded")
	}
	hashed := sha256.Sum256([]byte(message))
	err = rsa.VerifyPKCS1v15(&verifier.PrivateKey.PublicKey, crypto.SHA256, hashed[:], sigBytes)
	if err != nil {
		return fmt.Errorf("verify signature with public key err:%s", err.Error())
	}
	return nil
}

func checkParameter(ctx context.Context, message, signature string) error {
	if ctx == nil {
		return fmt.Errorf("context is nil, verifier need input context.Context")
	}
	if strings.TrimSpace(message) == "" {
		return fmt.Errorf("message is empty, verifier need input message")
	}
	if strings.TrimSpace(signature) == "" {
		return fmt.Errorf("signature is empty, verifier need input signature")
	}
	return nil
}

// NewSHA256WithRSAVerifier 使用 pri 初始化 SHA256WithRSAVerifier
func NewSHA256WithRSAVerifier(pri *rsa.PrivateKey) *SHA256WithRSAVerifier {
	return &SHA256WithRSAVerifier{PrivateKey: pri}
}
