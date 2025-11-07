package pay

import (
	"context"
	"yinglianai.com/internal/consts"

	"yinglianai.com/api/pay"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/service"
)

var (
	SellerRecord = cSellerRecord{}
)

type cSellerRecord struct{}

// List 交易明细表
func (c *cSellerRecord) List(ctx context.Context, req *pay.RecordListReq) (res *pay.RecordListRes, err error) {
	res = &pay.RecordListRes{}
	storeId := service.BizCtx().GetStoreId(ctx)

	//if req.ChangeType == 1 {
	//	input.Where.TradeTypeId = []uint{
	//		consts.TRADE_TYPE_SHOPPING,
	//		consts.TRADE_TYPE_TRANSFER,
	//		consts.TRADE_TYPE_WITHDRAW,
	//		consts.TRADE_TYPE_REFUND_PAY,
	//		consts.TRADE_TYPE_COMMISSION_TRANSFER,
	//	}
	//}
	//if req.ChangeType == 2 {
	//	input.Where.TradeTypeId = []uint{
	//		consts.TRADE_TYPE_DEPOSIT,
	//		consts.TRADE_TYPE_SALES,
	//		consts.TRADE_TYPE_COMMISSION,
	//		consts.TRADE_TYPE_REFUND_GATHERING,
	//		consts.TRADE_TYPE_TRANSFER_GATHERING,
	//	}
	//}

	// 查询交易明细列表
	result, err := service.ConsumeRecord().RecordList(ctx, &model.SellerConsumeRecordListInput{
		StoreId:         storeId,
		RecordType:      req.RecordType,
		PaginationInput: req.PaginationInput,
	})
	if err != nil {
		return nil, err
	}
	res = (*pay.RecordListRes)(result)
	return res, nil
}

// List 交易明细表
func (c *cSellerRecord) ListPC(ctx context.Context, req *pay.SellerRecordListForPCReq) (res *pay.SellerRecordListForPCRes, err error) {
	res = &pay.SellerRecordListForPCRes{
		Items: make([]*model.SellerConsumeRecordPCVo, 0),
	}
	storeId := service.BizCtx().GetStoreId(ctx)

	// 查询交易明细列表
	result, err := service.ConsumeRecord().RecordListForSellerPC(ctx, &model.SellerConsumeRecordPCListInput{
		StoreId:         storeId,
		RecordType:      req.RecordType,
		DealStatus:      req.DealStatus,
		OrderId:         req.OrderId,
		StartTime:       req.StartTime,
		EndTime:         req.EndTime,
		PaginationInput: req.PaginationInput,
	})
	if err != nil {
		return nil, err
	}
	res = (*pay.SellerRecordListForPCRes)(result)
	return res, nil
}

// AccountList 资金账号概览
func (c *cSellerRecord) AccountListPC(ctx context.Context, req *pay.SellerAccountListForPCReq) (res *pay.SellerAccountListForPCRes, err error) {
	res = &pay.SellerAccountListForPCRes{
		Items: make([]*model.SellerAccountListPCVo, 0),
	}
	storeId := service.BizCtx().GetStoreId(ctx)

	// 查询资金账号列表
	result, err := service.ConsumeRecord().AccountListForSellerPC(ctx, &model.SellerAccountListPCInput{
		StoreId:         storeId,
		StartTime:       req.StartTime,
		EndTime:         req.EndTime,
		TimeType:        req.TimeType,
		PaginationInput: req.PaginationInput,
	})
	if err != nil {
		return res, err
	}
	res = (*pay.SellerAccountListForPCRes)(result)
	return res, nil
}

// AccountDetail 资金账号概览的详情
func (c *cSellerRecord) AccountDetailPC(ctx context.Context, req *pay.SellerAccountDetailForPCReq) (res *pay.SellerAccountDetailForPCRes, err error) {
	res = &pay.SellerAccountDetailForPCRes{
		Items: make([]*model.SellerAccountDetailPCVo, 0),
	}
	storeId := service.BizCtx().GetStoreId(ctx)

	// 查询资金账号列表
	result, err := service.ConsumeRecord().AccountDetailForSellerPC(ctx, &model.SellerAccountDetailPCInput{
		StoreId:   storeId,
		StartTime: req.StartTime,
		EndTime:   req.EndTime,
	})
	if err != nil {
		return res, err
	}
	res = (*pay.SellerAccountDetailForPCRes)(result)
	return res, nil
}

// AccountRecordList 资金对账单的明细列表
func (c *cSellerRecord) AccountRecordList(ctx context.Context, req *pay.SellerStatementRecordListForPCReq) (res *pay.SellerStatementRecordListForPCRes, err error) {
	res = &pay.SellerStatementRecordListForPCRes{
		Items: make([]*model.SellerStatementRecordPCVo, 0),
	}
	storeId := service.BizCtx().GetStoreId(ctx)

	result, err := service.ConsumeRecord().AccountRecordListForSellerPC(ctx, &model.SellerAccountRecordListPCInput{
		StoreId:         storeId,
		StartTime:       req.StartTime,
		EndTime:         req.EndTime,
		TradeType:       req.TradeType,
		BuyerStoreName:  req.BuyerStoreName,
		OrderId:         req.OrderId,
		PaginationInput: req.PaginationInput,
	})
	if err != nil {
		return res, err
	}
	res = (*pay.SellerStatementRecordListForPCRes)(result)
	return res, nil
}

// AccountRecordDetail 资金对账单的明细
func (c *cSellerRecord) AccountRecordDetail(ctx context.Context, req *pay.SellerStatementRecordDetailForPCReq) (res *pay.SellerStatementRecordDetailForPCRes, err error) {
	res = &pay.SellerStatementRecordDetailForPCRes{
		AccountType: consts.STATEMENT_ACCOUNT_TYPE_BALANCE,
	}
	storeId := service.BizCtx().GetStoreId(ctx)

	result, err := service.ConsumeRecord().AccountRecordDetailForSellerPC(ctx, &model.SellerAccountRecordDetailPCInput{
		StoreId: storeId,
		OrderId: req.OrderId,
	})
	if err != nil {
		return res, err
	}
	res = (*pay.SellerStatementRecordDetailForPCRes)(result)
	return res, nil
}
