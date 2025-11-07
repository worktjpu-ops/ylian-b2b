package service

import (
	"context"

	"yinglianai.com/internal/model"
)

type (
	IOSS interface {
		Init(ctx context.Context)
		// GetPresigned 获取预签名
		GetPresigned(ctx context.Context, in *model.OSSPostSignatureInput) (*model.OSSPostSignatureOutput, error)
	}
)

var (
	localOSS IOSS
)

func OSS() IOSS {
	if localOSS == nil {
		panic("implement not found for interface IOSS, forgot register?")
	}
	return localOSS
}

func RegisterOSS(i IOSS) {
	localOSS = i
}
