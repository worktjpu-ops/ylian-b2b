package pay

import (
	"context"

	"yinglianai.com/api/pay"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/service"
)

var (
	BuyerRecord = cBuyerRecord{}
)

type cBuyerRecord struct{}

// List 交易明细表
func (c *cBuyerRecord) List(ctx context.Context, req *pay.BuyerRecordListReq) (res *pay.BuyerRecordListRes, err error) {
	res = &pay.BuyerRecordListRes{
		Items: make([]*model.BuyerConsumeRecordVo, 0),
	}

	storeId := service.BizCtx().GetStoreId(ctx)

	// 查询交易明细列表
	result, err := service.ConsumeRecord().RecordListForBuyer(ctx, &model.BuyerConsumeRecordListInput{
		StoreId:    storeId,
		RecordType: req.RecordType,
		Search:     req.Search,
		//Scope:            req.Scope,
		//TradeTypeId:      req.TradeTypeId,
		//PaymentTypeId:    req.PaymentTypeId,
		//PaymentChannelId: req.PaymentChannelId,
		PaginationInput: req.PaginationInput,
	})
	if err != nil {
		return res, err
	}
	res = (*pay.BuyerRecordListRes)(result)
	return res, nil
}
