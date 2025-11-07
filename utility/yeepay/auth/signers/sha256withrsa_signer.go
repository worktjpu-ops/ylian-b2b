package signers

import (
	"context"
	"crypto/rsa"
	"encoding/base64"
	"errors"
	"fmt"
)

// SHA256WithRSASigner Sha256WithRSA 数字签名生成器
type SHA256WithRSASigner struct {
	PrivateKey *rsa.PrivateKey // 商户私钥
}

// Sign 对信息使用 SHA256WithRSA 算法进行签名
func (s *SHA256WithRSASigner) Sign(_ context.Context, message string) (string, error) {
	if s.PrivateKey == nil {
		return "", errors.New("privateKey can't be nil")
	}
	signature, err := SignSHA256WithRSA([]byte(message), s.PrivateKey)
	if err != nil {
		return "", fmt.Errorf("[%w]: %+v", errors.New("signature error"), err)
	}
	return base64.StdEncoding.EncodeToString(signature), nil
}

// Algorithm 返回使用的签名算法：SHA256-RSA2048
func (s *SHA256WithRSASigner) Algorithm() string {
	return "SHA256"
}
