package signers

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"fmt"
)

// SignSHA256WithRSA 通过私钥对字符串以 SHA256WithRSA 算法生成签名信息
func SignSHA256WithRSA(source []byte, privateKey *rsa.PrivateKey) (signature []byte, err error) {
	if privateKey == nil {
		return nil, fmt.Errorf("private key should not be nil")
	}
	h := crypto.Hash.New(crypto.SHA256)
	_, err = h.Write(source)
	if err != nil {
		return nil, nil
	}
	hashed := h.Sum(nil)
	return rsa.SignPKCS1v15(rand.Reader, privateKey, crypto.SHA256, hashed)
}
