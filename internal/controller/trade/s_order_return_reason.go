package trade

import (
	"context"

	"yinglianai.com/api/trade"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/core/ml"
)

var (
	SellerOrderReturnReaso = cSellerOrderReturnReason{}
)

type cSellerOrderReturnReason struct{}

func (c *cSellerOrderReturnReason) List(ctx context.Context, req *trade.OrderReturnReasonListReq) (res *trade.OrderReturnReasonListRes, err error) {
	input := do.OrderReturnReasonListInput{
		BaseList: ml.BaseList{
			Sort: ml.ORDER_BY_ASC,
			Sidx: dao.OrderReturnReason.Columns().ReturnReasonSort,
		},
	}

	var result, errSrv = service.OrderReturnReason().Find(ctx, &input)
	if errSrv != nil {
		return nil, errSrv
	}

	res = (*trade.OrderReturnReasonListRes)(&result)

	return
}
