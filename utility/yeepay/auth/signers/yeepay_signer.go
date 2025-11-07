package signers

import (
	"context"
	"crypto/rsa"
	"encoding/base64"
	"errors"
	"fmt"
)

// YopRSASigner Sha256WithRSA 数字签名生成器
type YopRSASigner struct {
	*SHA256WithRSASigner
}

// Sign 易宝特有签名
func (s *YopRSASigner) Sign(_ context.Context, message string) (string, error) {
	if s.PrivateKey == nil {
		return "", errors.New("privateKey can't be nil")
	}
	signature, err := SignSHA256WithRSA([]byte(message), s.PrivateKey)
	if err != nil {
		return "", fmt.Errorf("[%s]: %+v", errors.New("signature error"), err)
	}
	return base64.RawURLEncoding.EncodeToString(signature) + "$" + s.Algorithm(), nil
}

// NewYopRSASigner 创建一个yop 签名器
func NewYopRSASigner(pri *rsa.PrivateKey) *YopRSASigner {
	return &YopRSASigner{&SHA256WithRSASigner{PrivateKey: pri}}
}
