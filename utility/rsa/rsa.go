package rsa

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"

	"yinglianai.com/internal/packed"
)

var labelOAEP = []byte("o1!l0iloOi1ll")

// MarshalPKCS1Plaintext 编码加密
func MarshalPKCS1Plaintext(key *rsa.PrivateKey, message []byte) (secret string, err error) {
	public := key.PublicKey

	hash := sha256.New()

	msgLen := len(message)
	step := public.Size() - 2*hash.Size() - 2
	var encryptedBytes []byte

	for start := 0; start < msgLen; start += step {
		finish := start + step
		if finish > msgLen {
			finish = msgLen
		}

		encryptedBlockBytes, errEcy := rsa.EncryptPKCS1v15(rand.Reader, &public, message[start:finish])
		if errEcy != nil {
			return "", err
		}

		encryptedBytes = append(encryptedBytes, encryptedBlockBytes...)
	}
	return base64.StdEncoding.EncodeToString(encryptedBytes), nil
}

// ParesPKCS1Ciphertext 解码加密文本
func ParesPKCS1Ciphertext(key *rsa.PrivateKey, secret string) (message []byte, err error) {
	decodeString, err := base64.StdEncoding.DecodeString(secret)
	if err != nil {
		return nil, err
	}

	msgLen := len(decodeString)
	step := key.PublicKey.Size()
	var decryptedBytes []byte

	for start := 0; start < msgLen; start += step {
		finish := start + step
		if finish > msgLen {
			finish = msgLen
		}

		decryptedBlockBytes, errDcy := rsa.DecryptPKCS1v15(rand.Reader, key, decodeString[start:finish])
		if errDcy != nil {
			return nil, err
		}

		decryptedBytes = append(decryptedBytes, decryptedBlockBytes...)
	}
	return decryptedBytes, nil
}

// MarshalRSAPlaintext 编码加密
func MarshalRSAPlaintext(message []byte) (secret string, err error) {
	key, _ := x509.ParsePKCS1PrivateKey(packed.ExternalRSA())
	public := key.PublicKey

	hash := sha256.New()

	msgLen := len(message)
	step := public.Size() - 2*hash.Size() - 2
	var encryptedBytes []byte

	for start := 0; start < msgLen; start += step {
		finish := start + step
		if finish > msgLen {
			finish = msgLen
		}

		encryptedBlockBytes, errEcy := rsa.EncryptOAEP(hash, rand.Reader, &public, message[start:finish], labelOAEP)
		if errEcy != nil {
			return "", errEcy
		}

		encryptedBytes = append(encryptedBytes, encryptedBlockBytes...)
	}

	return base64.StdEncoding.EncodeToString(encryptedBytes), nil
}

// ParseRSACiphertext 解码加密文本
func ParseRSACiphertext(secret string) (message []byte, err error) {
	decodeString, err := base64.StdEncoding.DecodeString(secret)
	if err != nil {
		return nil, err
	}
	private, err := x509.ParsePKCS1PrivateKey(packed.ExternalRSA())
	if err != nil {
		return nil, err
	}

	msgLen := len(decodeString)
	step := private.PublicKey.Size()
	hash := sha256.New()
	var decryptedBytes []byte

	for start := 0; start < msgLen; start += step {
		finish := start + step
		if finish > msgLen {
			finish = msgLen
		}

		decryptedBlockBytes, errDcy := rsa.DecryptOAEP(hash, rand.Reader, private, decodeString[start:finish], labelOAEP)
		if errDcy != nil {
			return nil, errDcy
		}

		decryptedBytes = append(decryptedBytes, decryptedBlockBytes...)
	}

	return decryptedBytes, nil
}
