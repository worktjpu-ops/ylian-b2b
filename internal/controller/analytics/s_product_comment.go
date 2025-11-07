package analytics

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/api/analytics"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/core/ml"
)

var (
	SellerProductComment = cSellerProductComment{}
)

type cSellerProductComment struct{}

func (c *cSellerProductComment) GetProductCommentList(ctx context.Context, req *analytics.SellerProductCommentListReq) (
	res analytics.SellerProductCommentListRes, err error) {
	input := model.ProductCommentListInput{}
	err = gconv.Scan(req, &input)
	if err != nil {
		glog.Warning(ctx, "gconv.Scan err", err)
		return nil, gerror.New("参数校验失败")
	}
	input.Where.StoreId = service.BizCtx().GetStoreId(ctx)
	err = ml.ConvertReqToInputWhere(req, &input.Where, &input.WhereExt)
	if err != nil {
		glog.Warning(ctx, "ml.ConvertReqToInputWhere err", err)
		return nil, gerror.New("参数校验失败")
	}

	res, err = service.ProductComment().GetList(ctx, &input)
	return
}
