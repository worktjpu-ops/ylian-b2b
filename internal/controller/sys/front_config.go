package sys

import (
	"context"
	"crypto/x509"
	"encoding/base64"

	"yinglianai.com/api/sys"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/packed"
	"yinglianai.com/internal/service"
)

// =========================== 用户端使用 =============================

// Info 站点配置信息

func (c *cConfig) Info(ctx context.Context, req *sys.ConfigInfoReq) (res sys.ConfigInfoRes, err error) {
	return service.ConfigBase().GetSiteInfo(ctx, req.SourceUccCode)
}

func (c *cConfig) PublicKey(_ context.Context, _ *sys.ConfigPublicKeyReq) (res sys.ConfigPublicKeyRes, err error) {
	publicKeyBytes := x509.MarshalPKCS1PublicKey(&packed.LoginRSA().PublicKey)
	res.PublicKey = base64.StdEncoding.EncodeToString(publicKeyBytes)

	return
}

func (c *cConfig) GetPcHelp(ctx context.Context, req *sys.GetPcHelpReq) (res sys.GetPcHelpRes, err error) {
	// 定义配置键
	keys := "page_pc_help"

	// 获取配置项
	pagePcHelp := service.ConfigBase().GetStr(ctx, keys, "")

	// 构建返回结果
	res = sys.GetPcHelpRes{}

	res.PagePcHelp = pagePcHelp

	return
}

// SavePcHelp 保存站点帮助
func (c *cConfig) SavePcHelp(ctx context.Context, req *sys.SavePcHelpReq) (res *sys.SavePcHelpRes, err error) {
	configBase := &do.ConfigBase{
		ConfigKey:      "page_pc_help",
		ConfigValue:    req.PcHelp,
		ConfigTypeId:   0,
		ConfigDatatype: "text",
		ConfigBuildin:  true,
	}

	_, err = service.ConfigBase().Save(ctx, configBase)
	if err != nil {
		return nil, err
	}

	res = &sys.SavePcHelpRes{}
	return res, nil
}
