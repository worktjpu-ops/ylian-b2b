package verifiers

import (
	"context"
	"crypto"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"fmt"
	"strings"

	"yinglianai.com/utility/yeepay/consts"
)

// SHA256WithRSAPubkeyVerifier 数字签名验证器,使用易宝支付提供的公钥验证签名
type SHA256WithRSAPubkeyVerifier struct {
	keyID     string
	publicKey rsa.PublicKey
}

// Verify 使用易宝支付提供的公钥验证签名
func (v *SHA256WithRSAPubkeyVerifier) Verify(ctx context.Context, serialNumber, message, signature string) error {
	if ctx == nil {
		return fmt.Errorf("verify failed: context is nil")
	}
	if v.keyID != serialNumber {
		return fmt.Errorf("verify failed: key-id[%s] does not match serial number[%s]", v.keyID, serialNumber)
	}
	var sigBytes []byte
	var err error
	if strings.Contains(signature, "*") || strings.Contains(signature, "+") || strings.Contains(signature, "=") {
		sigBytes, err = base64.StdEncoding.DecodeString(signature)
	} else {
		sigBytes, err = base64.RawURLEncoding.DecodeString(signature)
	}
	if err != nil {
		return fmt.Errorf("verify failed: signature is not base64 encoded")
	}
	hashed := sha256.Sum256([]byte(message))
	err = rsa.VerifyPKCS1v15(&v.publicKey, crypto.SHA256, hashed[:], sigBytes)
	if err != nil {
		return fmt.Errorf("verify signature with public key error:%s", err.Error())
	}
	return nil
}

// GetSerial 获取可验签的公钥序列号
func (v *SHA256WithRSAPubkeyVerifier) GetSerial(_ context.Context) (string, error) {
	return v.keyID, nil
}

// NewSHA256WithRSAPubkeyVerifier 使用 rsa.PublicKey 初始化验签器
func NewSHA256WithRSAPubkeyVerifier(keyID string, publicKey rsa.PublicKey) *SHA256WithRSAPubkeyVerifier {
	return &SHA256WithRSAPubkeyVerifier{keyID: keyID, publicKey: publicKey}
}

func parsePubKey(key string) (*rsa.PublicKey, error) {
	decodeString, err := base64.StdEncoding.DecodeString(key)
	if err != nil {
		return nil, err
	}
	pubKey, err := x509.ParsePKIXPublicKey(decodeString)
	if err != nil {
		return nil, err
	}
	return pubKey.(*rsa.PublicKey), nil
}

// NewYopPayPubKeyVerifier 使用 rsa.PublicKey 初始化验签器
func NewYopPayPubKeyVerifier() *SHA256WithRSAPubkeyVerifier {
	pubKey, err := parsePubKey(consts.PlatformPubKey)
	if err != nil {
		panic("error yop public key")
	}
	return &SHA256WithRSAPubkeyVerifier{keyID: consts.RsaSignatureType, publicKey: *pubKey}
}
