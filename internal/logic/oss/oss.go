package oss

import (
	"context"
	"fmt"
	"yinglianai.com/utility"

	"github.com/aliyun/aliyun-oss-go-sdk/oss"
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/service"
)

type sOSS struct {
	oss *aliyunOSS
}

// Init 用来初始化 OSS
// 一个利用 s3 来实现通用化的库 https://github.com/eleven26/goss
func (s *sOSS) Init(ctx context.Context) {
	if utility.IsDemo(ctx) {
		return
	}

	accessKeyId := g.Cfg("upload").MustGetWithEnv(ctx, "oss.aliyun.accessKeyId").String()
	accessKeySecret := g.Cfg("upload").MustGetWithEnv(ctx, "oss.aliyun.accessKeySecret").String()
	endpoint := g.Cfg("upload").MustGetWithEnv(ctx, "oss.aliyun.endpoint").String()

	s.oss = newAliyunOSS(endpoint, accessKeyId, accessKeySecret)
	s.oss.defaultBucket = g.Cfg("upload").MustGetWithEnv(ctx, "oss.aliyun.bucket").String()

	// todo 判断存储桶是否存在
	// 添加固定策略，跨域等
	client, err := oss.New(endpoint, accessKeyId, accessKeySecret)
	if err != nil {
		panic(fmt.Errorf("init oss %w", err))
	}

	// Remove other bucket
	lbr, err := client.ListBuckets()
	if err != nil {
		panic(fmt.Errorf("init oss %w", err))
	}
	fmt.Println(lbr)
}

func (s *sOSS) GetPresigned(ctx context.Context, in *model.OSSPostSignatureInput) (*model.OSSPostSignatureOutput, error) {
	if utility.IsDemo(ctx) {
		return &model.OSSPostSignatureOutput{
			AccessKeyId: "",
			Signature:   "E5Ec/XCpppbixD00tvXSzEzSb6M=",
			Policy:      "eyJleHBpcmF0aW9uIjoiMjAyNS0xMS0wNFQwOTowMzoxOFoiLCJjb25kaXRpb25zIjpbWyJpbiIsIiRjb250ZW50LXR5cGUiLFsiaW1hZ2UvanBnIiwiaW1hZ2UvanBlZyIsImltYWdlL3BuZyIsImltYWdlL2dpZiIsImltYWdlL3dlYnAiLCJpbWFnZS9ibXAiXV0sWyJjb250ZW50LWxlbmd0aC1yYW5nZSIsMCwzMzU1NDQzMl0sWyJlcSIsIiRrZXkiLCJpbWFnZS8wMS8yMDI1LTExLTA0L1VTUkgvVVNSSGFJbFkyclI2UFZMZmVTaTc5U3g1MVloOWVBQXIuanBnIl1dfQ",
			Host:        "https://oss-yinglian-dev.oss-cn-shenzhen.aliyuncs.com",
			Filename:    "image/01/2025-11-05/GYmQ/GYmQwmGN6hOlU5KZ7Htoe2D097Mc0QAy.png",
		}, nil
	}
	return s.oss.GetPostSignature(in)
}

func init() {
	service.RegisterOSS(NewOSS())
}

func NewOSS() *sOSS {
	return &sOSS{}
}
