package pt

import (
	"context"

	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/utility/core/ml"

	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/api/pt"
	"yinglianai.com/internal/service"
)

var (
	BuyerProductComment = cBuyerProductComment{}
)

type cBuyerProductComment struct{}

func (c *cBuyerProductComment) List(ctx context.Context, req *pt.BuyerPtCommentReq) (res *pt.BuyerPtCommentRes, err error) {
	input := model.ProductCommentListInput{}
	if err := gconv.Scan(req, &input); err != nil {
		return nil, err
	}

	service.StoreCustomer().InjectSellerStoreIdsOfBuyerFromCtx(
		ctx,
		&input.BaseList.WhereExt,
		dao.ProductComment.Columns().StoreId,
	)

	if err := ml.ConvertReqToInputWhere(req, &input.Where, &input.WhereExt); err != nil {
		return nil, err
	}

	result, errSrv := service.ProductComment().GetList(ctx, &input)

	if errSrv != nil {
		return nil, errSrv
	}

	if err := gconv.Scan(result, &res); err != nil {
		return nil, err
	}

	return
}
