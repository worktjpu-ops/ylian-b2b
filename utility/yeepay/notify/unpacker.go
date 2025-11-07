package notify

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"strings"
)

// Unpacker 易宝专用解包器
type Unpacker interface {
	Unpack(ctx context.Context, req *http.Request) (content, signature []byte, err error)
}

type YopUnpack struct {
	pri *rsa.PrivateKey
}

func (u *YopUnpack) Unpack(_ context.Context, req *http.Request) (content, signature []byte, err error) {
	err = req.ParseForm()
	if err != nil {
		return nil, nil, err
	}
	callback := req.FormValue("response")
	cipherText := strings.Split(callback, "$")
	if len(cipherText) != 4 {
		return nil, nil, errors.New("response invalid")
	}
	aesKeyCipherText, err := base64.RawURLEncoding.DecodeString(cipherText[0])
	if err != nil {
		return nil, nil, err
	}
	randomKey, err := rsa.DecryptPKCS1v15(rand.Reader, u.pri, aesKeyCipherText)
	if err != nil {
		return nil, nil, fmt.Errorf("decrypt random key error: %v", err)
	}

	cipherBytes, err := u.base64Decode(cipherText[1])
	if err != nil {
		return nil, nil, fmt.Errorf("base64 decode error: %v", err)
	}
	originalText, err := AesECBDecrypt(cipherBytes, randomKey)
	if err != nil {
		return nil, nil, err
	}
	dollarPosition := bytes.LastIndex(originalText, []byte("$"))
	return originalText[:dollarPosition], originalText[dollarPosition+1:], nil
}

// base64Decode 解析 yop 非标 base64_encode
func (u *YopUnpack) base64Decode(b string) ([]byte, error) {
	b = strings.Replace(b, "-", "+", -1)
	b = strings.Replace(b, "_", "/", -1)
	r, err := base64.RawStdEncoding.DecodeString(b)
	if err != nil {
		return nil, fmt.Errorf("base64 decode error %w", err)
	}
	return r, nil
}

func NewYopUnpack(pri *rsa.PrivateKey) *YopUnpack {
	return &YopUnpack{pri: pri}
}
