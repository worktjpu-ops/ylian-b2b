package auth

import (
	"context"
	"net/http"
)

// Validator 应答报文验证器
//
//go:generate mockgen -source=validator.go -package=auth -destination=mock_validator.go
type Validator interface {
	Validate(ctx context.Context, response *http.Response, bs []byte) error // 对 HTTP 应答报文进行验证
	GetAcceptSerial(ctx context.Context) (serial string, err error)         // 客户端可以处理的证书或者公钥序列号
}
