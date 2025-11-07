package logic

import (
	"context"
	"fmt"
	"path/filepath"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/grand"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/service"
)

type sUpload struct{}

// 初始化
func init() {
	service.RegisterUpload(New())
}

func New() *sUpload {
	return &sUpload{}
}

func (s *sUpload) getNewFilename(filename, materialType, priType string) string {
	ext := filepath.Ext(filename)
	if ext == "" {
		// todo 进一步检查文件后缀
		return ""
	}
	uuid := grand.S(32)
	date := time.Now().Format(time.DateOnly)

	// 例如：image/putong/2021-01-01/uuid/uuid.jpg
	return fmt.Sprintf("%s/%s/%s/%s/%s%s", materialType, priType, date, uuid[:4], uuid, ext)
}

// GetUploadSign 获取上传签名
func (s *sUpload) GetUploadSign(ctx context.Context, in *model.UploadSignInput) (out *model.UploadSignOutput, err error) {
	filename := s.getNewFilename(in.Filename, in.MaterialType, "01") // todo 修改类型
	maxSize, err := g.Cfg("upload").Get(ctx, fmt.Sprintf("upload.%s.max_size", in.MaterialType))
	if err != nil {
		return nil, err
	}
	allowType, err := g.Cfg("upload").Get(ctx, fmt.Sprintf("upload.%s.allow_types", in.MaterialType))
	if err != nil {
		return nil, err
	}
	signExpire, err := g.Cfg("upload").Get(ctx, "upload.sign_expire_sec")
	if err != nil {
		return nil, err
	}
	sign, err := service.OSS().GetPresigned(ctx, &model.OSSPostSignatureInput{
		Filename:    filename,
		ExpireInSec: signExpire.Int64(),
		FileSize:    maxSize.Int(),
		FileType:    allowType.Strings(),
	})
	if err != nil {
		return nil, err
	}
	out = &model.UploadSignOutput{}
	out.OSSPostSignatureOutput = *sign
	return
}
