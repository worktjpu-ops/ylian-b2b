package sys

import (
	"context"

	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/api/sys"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/service"
)

// 用户控制器管理对象
var SellerUpload = new(cSellerUpload)

type cSellerUpload struct{}

func (c *cSellerUpload) GetUploadSign(ctx context.Context, req *sys.SellerUploadSignReq) (out *sys.UploadSignRes, err error) {
	in := model.UploadSignInput{}
	if err := gconv.Scan(req, &in); err != nil {
		return nil, err
	}
	sign, err := service.Upload().GetUploadSign(ctx, &in)
	if err != nil {
		return nil, err
	}
	if err := gconv.Scan(sign, &out); err != nil {
		return nil, err
	}
	return
}

func (c *cSellerUpload) UploadDone(ctx context.Context, req *sys.SellerUploadDoneReq) (out *sys.UploadDoneRes, err error) {
	// todo 修改 oss 上的标签，不让他过期
	_, err = service.MaterialBase().Add(ctx, &do.MaterialBase{
		GalleryId:    req.GalleryId,
		MaterialType: req.MaterialType,
		UserId:       service.BizCtx().GetUserId(ctx),
		StoreId:      service.BizCtx().GetStoreId(ctx),
		MaterialName: req.Filename,
		MaterialAlt:  req.Filename,
		MaterialUrl:  req.Url,
	})
	return
}
