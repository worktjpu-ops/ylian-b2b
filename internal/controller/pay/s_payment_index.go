package pay

import (
	"context"

	"github.com/gogf/gf/v2/os/glog"
	"github.com/gogf/gf/v2/text/gstr"
	"github.com/gogf/gf/v2/util/gconv"
	"yinglianai.com/api/pay"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/service"
)

var (
	SellerPaymentIndex = cSellerPaymentIndex{}
)

type cSellerPaymentIndex struct{}

// OffLineBankPay 货到付款支付
func (c *cSellerPaymentIndex) OffLineBankPay(ctx context.Context, req *pay.SellerOffLineBankReq) (res *pay.SellerOffLineBankRes, err error) {
	in := &model.SellerPayMetVo{
		PaymentMetId:     consts.PAYMENT_MET_OFFLINE,
		PaymentChannelId: consts.PAYMENT_CHANNEL_BANK_TRANSFER,
		PaymentTypeId:    consts.PAYMENT_TYPE_OFFLINE,
	}
	if err := gconv.Struct(req, in); err != nil {
		return nil, err
	}
	storeId := service.BizCtx().GetStoreId(ctx)

	// 初始化支付结果
	res = &pay.SellerOffLineBankRes{
		OrderId: gstr.Join(req.OrderId, ","),
		Paid:    false,
	}

	// 处理支付
	processPayOutput, err := service.ConsumeTrade().OffLineBankPay(ctx, in)
	if err != nil {
		glog.Warningf(ctx, "pay failed, storeId %v err: %v", storeId, err)
		return nil, err
	}
	res.Paid = processPayOutput.Paid

	return
}

// OffLineCashPay 供应商线下现金支付
func (c *cSellerPaymentIndex) OffLineCashPay(ctx context.Context, req *pay.SellerOffLineCashReq) (res *pay.SellerOffLineCashRes, err error) {
	in := &model.SellerPayMetVo{
		PaymentMetId:     consts.PAYMENT_MET_OFFLINE,
		PaymentChannelId: consts.PAYMENT_CHANNEL_CASH,
		PaymentTypeId:    consts.PAYMENT_TYPE_OFFLINE,
	}
	if err := gconv.Struct(req, in); err != nil {
		return nil, err
	}
	storeId := service.BizCtx().GetStoreId(ctx)

	// 初始化支付结果
	res = &pay.SellerOffLineCashRes{
		OrderId: gstr.Join(req.OrderId, ","),
		Paid:    false,
	}

	// 处理支付
	processPayOutput, err := service.ConsumeTrade().OffLineCashPay(ctx, in)
	if err != nil {
		glog.Warningf(ctx, "pay failed, storeId %v err: %v", storeId, err)
		return nil, err
	}
	res.Paid = processPayOutput.Paid

	return
}
