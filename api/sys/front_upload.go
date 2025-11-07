package sys

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model"
)

type UploadSignReq struct {
	g.Meta       `path:"/sys/upload/sign" tags:"upload" method:"get" summary:"上传" dc:"获取上传签名"`
	GalleryId    uint64 `json:"gallery_id" d:"1000"`                                         // 分类编号
	MaterialType string `json:"material_type" d:"image" v:"required|in:image,video#请输入注册方式"` // 素材类型
	PriType      string `json:"pri_type"`                                                    // 私有类型
	Filename     string `json:"filename"`
}

type UploadSignRes struct {
	model.OSSPostSignatureOutput
}

type UploadDoneReq struct {
	g.Meta       `path:"/sys/upload/done" tags:"upload" method:"post" summary:"上传完成" dc:"上传结果"`
	GalleryId    uint64 `json:"gallery_id"         ` // 分类编号
	MaterialType string `json:"material_type"      ` // 素材类型
	PriType      string `json:"pri_type"`            // 私有类型
	Filename     string `json:"filename"`
	Url          string `json:"url"`
}

type UploadDoneRes struct {
}
