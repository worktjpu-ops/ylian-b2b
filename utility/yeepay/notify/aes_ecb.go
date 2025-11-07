package notify

import (
	"crypto/aes"
	"fmt"
)

// AesECBDecrypt 实现 AES-ECB 解密
func AesECBDecrypt(ciphertext, key []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	blockSize := block.BlockSize()
	if len(ciphertext)%blockSize != 0 {
		return nil, fmt.Errorf("ciphertext is not a multiple of the block size")
	}

	plaintext := make([]byte, len(ciphertext))
	for start := 0; start < len(ciphertext); start += blockSize {
		block.Decrypt(plaintext[start:start+blockSize], ciphertext[start:start+blockSize])
	}

	return PKCS7UnPadding(plaintext), nil
}

// PKCS7UnPadding 实现去除 PKCS7 填充
func PKCS7UnPadding(plaintext []byte) []byte {
	paddingLength := int(plaintext[len(plaintext)-1])
	return plaintext[:len(plaintext)-paddingLength]
}
