package verifiers

import (
	"context"
	"crypto"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"regexp"
)

// YopRSAVerifier Sha256WithRSA 数字签名验证器
type YopRSAVerifier struct {
	*SHA256WithRSAVerifier
}

func (s *YopRSAVerifier) GetSerial(_ context.Context) (serial string, err error) {
	//TODO implement me
	panic("implement me")
}

// Verify 易宝特有签名
func (s *YopRSAVerifier) Verify(ctx context.Context, serial, message, signature string) error {
	if signature == "" {
		return nil
	}
	message = regexp.MustCompile("[ \t\n]").ReplaceAllString(message, "")
	err := checkParameter(ctx, message, signature)
	if err != nil {
		return err
	}
	if s.SHA256WithRSAVerifier.PrivateKey == nil {
		return fmt.Errorf("verifier has no validator")
	}
	sigBytes, err := base64.RawURLEncoding.DecodeString(signature)
	if err != nil {
		return fmt.Errorf("verify failed: signature not base64 encoded")
	}
	hashed := sha256.Sum256([]byte(message))
	err = rsa.VerifyPKCS1v15(&s.SHA256WithRSAVerifier.PrivateKey.PublicKey, crypto.SHA256, hashed[:], sigBytes)
	if err != nil {
		return fmt.Errorf("verify signature with public key err:%s", err.Error())
	}
	return nil
}

// NewYopRSAVerifier 创建一个yop 验证器
func NewYopRSAVerifier(pri *rsa.PrivateKey) *YopRSAVerifier {
	return &YopRSAVerifier{NewSHA256WithRSAVerifier(pri)}
}
