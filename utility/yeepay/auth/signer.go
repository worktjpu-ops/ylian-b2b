package auth

import "context"

// Signer 签名器
//
//go:generate mockgen -source=signer.go -package=auth -destination=mock_signer.go
type Signer interface {
	Sign(ctx context.Context, message string) (string, error) // 对信息进行签名
	Algorithm() string                                        // 返回使用的签名算法
}
