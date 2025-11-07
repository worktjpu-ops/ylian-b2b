package service

import (
	"context"

	"yinglianai.com/internal/model"
)

type (
	IUpload interface {
		GetUploadSign(ctx context.Context, req *model.UploadSignInput) (out *model.UploadSignOutput, err error)
	}
)

var (
	localUpload IUpload
)

func Upload() IUpload {
	if localUpload == nil {
		panic("implement not found for interface IUpload, forgot register?")
	}
	return localUpload
}

func RegisterUpload(i IUpload) {
	localUpload = i
}
