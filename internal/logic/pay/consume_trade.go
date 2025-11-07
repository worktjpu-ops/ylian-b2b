package pay

import (
	"context"
	"net/http"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/shopspring/decimal"
	"yinglianai.com/utility/core/ml"
	"yinglianai.com/utility/pricing"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/text/gstr"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
)

type sConsumeTrade struct{}

func init() {
	service.RegisterConsumeTrade(NewConsumeTrade())
}

func NewConsumeTrade() *sConsumeTrade {
	return &sConsumeTrade{}
}

// Find 查询数据
func (s *sConsumeTrade) Find(ctx context.Context, in *model.ConsumeTradeListInput) (out []*entity.ConsumeTrade, err error) {
	out, err = dao.ConsumeTrade.Find(ctx, &in.BaseList, in.Where)

	return out, err
}

// List 分页读取
func (s *sConsumeTrade) List(ctx context.Context, in *model.ConsumeTradeListInput) (out *model.ConsumeTradeListOutput, err error) {
	out, err = dao.ConsumeTrade.List(ctx, &in.BaseList, in.Where)

	return out, err
}

// Add 新增
func (s *sConsumeTrade) Add(ctx context.Context, in *do.ConsumeTrade) (lastInsertId int64, err error) {
	lastInsertId, err = dao.ConsumeTrade.Add(ctx, in)
	if err != nil {
		return 0, err
	}
	return lastInsertId, err
}

// Edit 编辑
func (s *sConsumeTrade) Edit(ctx context.Context, in *do.ConsumeTrade) (affected int64, err error) {
	_, err = dao.ConsumeTrade.Edit(ctx, in.ConsumeTradeId, in)

	if err != nil {
		return 0, err
	}
	return
}

// Remove 删除多条记录模式
func (s *sConsumeTrade) Remove(ctx context.Context, id any) (affected int64, err error) {

	affected, err = dao.ConsumeTrade.Remove(ctx, id)

	if err != nil {
		return 0, err
	}

	return affected, err
}

// MoneyPay 余额支付
// Deprecated
func (s *sConsumeTrade) MoneyPay(ctx context.Context, ids string, deposit *model.PayMetVo) (out *model.ProcessPayOutput, err error) {
	out = &model.ProcessPayOutput{OrderId: ids}
	storeId := service.BizCtx().GetStoreId(ctx)
	splitOrder := gstr.Split(ids, ",")
	trades, err := dao.ConsumeTrade.Find(ctx, &ml.BaseList{
		WhereExt: []*ml.WhereExt{{
			Column: dao.ConsumeTrade.Columns().TradeIsPaid,
			Val:    consts.ORDER_PAID_STATE_YES,
			Symbol: ml.NE,
		}},
	}, &do.ConsumeTrade{OrderId: splitOrder, BuyerStoreId: storeId},
	)
	if err != nil {
		return nil, err
	}
	if len(trades) == 0 || len(trades) != len(splitOrder) {
		return nil, gerror.New("订单付款信息不存在")
	}
	if trades[0].TradeTypeId == consts.TRADE_TYPE_REPAYMENT {
		out.Paid = true
		return
	}
	now := gtime.Now()

	errTx := dao.ConsumeTrade.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		for _, trade := range trades {
			var tradeData do.ConsumeTrade
			tradeData.PaymentChannelId = deposit.PaymentChannelId
			tradeData.TradeIsPaid = consts.ORDER_PAID_STATE_YES
			tradeData.TradePaymentMoney = trade.TradePaymentAmount
			tradeData.TradePaidTime = now.UnixMilli()
			tradeData.PaymentTime = now
			_, errConsumeTrade := dao.ConsumeTrade.Edit(ctx, trade.ConsumeTradeId, &tradeData)
			if errConsumeTrade != nil {
				return errConsumeTrade
			}

			// 写入流水记录
			record := do.ConsumeRecord{
				OrderId:             trade.OrderId,
				UserId:              trade.BuyerId,
				UserNickname:        "",
				StoreId:             trade.BuyerStoreId,
				ChainId:             0,
				RecordTotal:         trade.TradePaymentAmount,
				RecordMoney:         trade.TradePaymentAmount,
				RecordCommissionFee: 0,
				RecordDate:          now,
				RecordYear:          now.Format("Y"),
				RecordMonth:         now.Format("n"),
				RecordDay:           now.Format("j"),
				RecordTitle:         trade.TradeTitle,
				RecordDesc:          trade.TradeDesc,
				RecordTime:          now.UnixMilli(),
				TradeTypeId:         trade.TradeTypeId,
				PaymentMetId:        deposit.PaymentMetId,
				PaymentTypeId:       deposit.PaymentTypeId,
				PaymentChannelId:    deposit.PaymentChannelId,
			}
			//1. 买家流水及订单扣除
			_, errConsumeRecord := dao.ConsumeRecord.Add(ctx, &record)
			if errConsumeRecord != nil {
				return errConsumeRecord
			}

			// 余额支付，直接扣除余额，（实际应该扣易宝的余额）
			_, errStoreResource := dao.StoreResource.Decrement(ctx, trade.BuyerStoreId, dao.StoreResource.Columns().UserMoney, trade.TradePaymentAmount)
			if errStoreResource != nil {
				return errStoreResource
			}

			//2. 卖家订单流水增加
			record.UserId = trade.SellerId
			record.UserNickname = ""
			record.StoreId = trade.StoreId
			record.ChainId = trade.ChainId
			record.TradeTypeId = consts.TRADE_TYPE_SALES
			record.PaymentTypeId = deposit.PaymentTypeId
			record.PaymentChannelId = deposit.PaymentChannelId
			record.RecordMoney = trade.TradeAmount
			record.RecordCommissionFee = trade.OrderCommissionFee

			_, errConsumeRecord = dao.ConsumeRecord.Add(ctx, &record)
			if errConsumeRecord != nil {
				return errConsumeRecord
			}

			//卖家收益，进入冻结
			_, errStoreResource = dao.StoreResource.Increment(ctx, trade.StoreId, dao.StoreResource.Columns().UserMoneyFrozen, record.RecordMoney)
			if errStoreResource != nil {
				return errStoreResource
			}

			_, errOrderInfo := dao.OrderInfo.Edit(ctx, trade.OrderId, &do.OrderInfo{PaymentTypeId: deposit.PaymentTypeId})
			if errOrderInfo != nil {
				return errOrderInfo
			}
			_, errSetPaidYes := service.Order().SetPaidYes(ctx, trade.OrderId)
			if errSetPaidYes != nil {
				return errSetPaidYes
			}
			// 涉及到的赊账退款，所需要的字段，应付款为0
			_, errOrderData := dao.OrderData.Edit(ctx, trade.OrderId, &do.OrderData{
				TradeAmount: trade.TradeAmount,
				RepayAmount: 0, //应付款为0
			})
			if errOrderData != nil {
				return errOrderData
			}
		}

		out.Paid = true
		return nil
	})
	if errTx != nil {
		g.Log().Error(ctx, errTx)
		return out, gerror.New("支付成功，但处理失败，请联系客服")
	}
	return
}

// CreditPay 信用（赊账）支付，主要处理订单状态，
// 使用额度进行支付，支付时间不会填充，等待还款后填充
func (s *sConsumeTrade) CreditPay(ctx context.Context, ids string, deposit model.PayMetVo) (out *model.ProcessPayOutput, err error) {
	storeId := service.BizCtx().GetStoreId(ctx)

	err = dao.ConsumeTrade.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		splitOrder := gstr.Split(ids, ",")
		trades, err := dao.ConsumeTrade.Find(ctx, &ml.BaseList{
			WhereExt: []*ml.WhereExt{{
				Column: dao.ConsumeTrade.Columns().TradeIsPaid,
				Val:    consts.ORDER_PAID_STATE_YES,
				Symbol: ml.NE,
			}},
		}, &do.ConsumeTrade{OrderId: splitOrder, BuyerStoreId: storeId},
		)
		if err != nil || len(trades) == 0 || len(trades) != len(splitOrder) {
			g.Log().Warning(ctx, "订单已支付或者不存在", err, "trades", len(trades))
			return gerror.New("订单已支付或者不存在")
		}

		depositTotalFee := decimal.NewFromFloat(0)
		for _, trade := range trades {
			depositTotalFee = depositTotalFee.Add(decimal.NewFromFloat(trade.TradePaymentAmount))
		}

		// 判断采购商信用额度是否足够
		storeResource, err := dao.StoreResource.Get(ctx, storeId)
		if err != nil || (storeResource.UserCredit > 0 && depositTotalFee.Cmp(decimal.NewFromFloat(storeResource.UserCredit)) > 0) {
			return gerror.NewCode(gcode.New(http.StatusBadRequest, "信用额度不足,无法支付", nil))
		}
		return s.transactionCreditPay(ctx, trades, deposit)
	})
	if err != nil {
		return nil, err
	}
	return &model.ProcessPayOutput{Paid: true}, nil
}

// transactionCreditPay 在事务中处理赊账支付
func (s *sConsumeTrade) transactionCreditPay(ctx context.Context, trades []*entity.ConsumeTrade, deposit model.PayMetVo) (err error) {
	now := gtime.Now()
	for _, trade := range trades {
		orderId := trade.OrderId

		var tradeData do.ConsumeTrade
		tradeData.PaymentChannelId = deposit.PaymentChannelId
		tradeData.TradePaymentCredit = trade.TradePaymentAmount

		// 先把手续费算好
		s.ApplyDiscount(trade, consts.PAYMENT_TYPE_CREDIT, 0, nil)
		tradeData.OrderCommissionFee = trade.OrderCommissionFee
		tradeData.TradePaymentAmount = trade.TradePaymentAmount
		tradeData.TradeDiscount = trade.TradeDiscount
		tradeData.TradeAmount = trade.TradeAmount
		_, errConsumeTrade := dao.ConsumeTrade.Edit(ctx, trade.ConsumeTradeId, &tradeData)
		if errConsumeTrade != nil {
			return errConsumeTrade
		}

		// 写入流水记录
		record := do.ConsumeRecord{
			OrderId:             trade.OrderId,
			UserId:              trade.BuyerId,
			UserNickname:        "",
			StoreId:             trade.BuyerStoreId,
			ChainId:             0,
			RecordTotal:         trade.TradePaymentAmount,
			RecordMoney:         trade.TradePaymentAmount,
			RecordCommissionFee: 0,
			RecordDate:          now,
			RecordYear:          now.Format("Y"),
			RecordMonth:         now.Format("n"),
			RecordDay:           now.Format("j"),
			RecordTitle:         trade.TradeTitle,
			RecordDesc:          trade.TradeDesc,
			RecordTime:          now.UnixMilli(),
			TradeTypeId:         trade.TradeTypeId,
			PaymentMetId:        deposit.PaymentMetId,
			PaymentTypeId:       deposit.PaymentTypeId,
			PaymentChannelId:    deposit.PaymentChannelId,
		}
		//1. 买家流水及订单扣除
		_, errConsumeRecord := dao.ConsumeRecord.Add(ctx, &record)
		if errConsumeRecord != nil {
			return errConsumeRecord
		}
		// 赊账支付，增加 使用信用 ， 可用信用 减少
		_, errStoreResource := dao.StoreResource.Edit(ctx, trade.BuyerStoreId, &do.StoreResource{
			UserCredit:     gdb.Raw(dao.StoreResource.Columns().UserCredit + "-" + decimal.NewFromFloat(trade.TradePaymentAmount).String()),
			UserCreditUsed: gdb.Raw(dao.StoreResource.Columns().UserCreditUsed + "+" + decimal.NewFromFloat(trade.TradePaymentAmount).String()),
		})
		if errStoreResource != nil {
			return errStoreResource
		}
		_, errOrderInfo := dao.OrderInfo.Edit(ctx, orderId, &do.OrderInfo{
			PaymentTypeId:     deposit.PaymentTypeId,
			CreditRepayStatus: consts.ORDER_CREDIT_REPAY_STATUS_NEED, //需要还款
		})
		if errOrderInfo != nil {
			return errOrderInfo
		}
		_, errSetPaidYes := service.Order().SetPaidYes(ctx, orderId)
		if errSetPaidYes != nil {
			return errSetPaidYes
		}
		// 涉及到的赊账退款，所需要的字段
		_, errOrderData := dao.OrderData.Edit(ctx, orderId, &do.OrderData{
			TradeAmount: trade.TradeAmount,
			RepayAmount: trade.TradePaymentAmount,
		})
		if errOrderData != nil {
			return errOrderData
		}
	}

	return
}

// ApplyDiscount 应用优惠
func (s *sConsumeTrade) ApplyDiscount(trade *entity.ConsumeTrade, paymentType uint, platformCommissionRate float64, mapPayActivity map[uint]*entity.StorePayActivity) {
	// 订单额
	tmpOrderPaymentAmount := decimal.NewFromFloat(trade.OrderPaymentAmount)
	tmpPaymentAmount := tmpOrderPaymentAmount
	if val, ok := mapPayActivity[trade.StoreId]; ok && uint(val.PaymentTypeId) == paymentType {
		tmpPaymentAmount = pricing.CalculateDiscount(tmpOrderPaymentAmount, decimal.NewFromFloat(val.CashDiscount))
	}
	// 优惠金额
	tradeDiscount := tmpOrderPaymentAmount.Sub(tmpPaymentAmount).Round(2).Neg()
	orderCommissionFee := pricing.CalculateCommissionFee(tmpPaymentAmount, decimal.NewFromFloat(platformCommissionRate))
	tradeAmount := tmpPaymentAmount.Sub(orderCommissionFee)

	trade.OrderCommissionFee, _ = orderCommissionFee.Float64()
	trade.TradePaymentAmount, _ = tmpPaymentAmount.Float64()
	trade.TradeDiscount, _ = tradeDiscount.Float64()
	trade.TradeAmount, _ = tradeAmount.Float64()
}

// transactionDeliveryPay 在事务中处理货到付款支付
func (s *sConsumeTrade) transactionDeliveryPay(ctx context.Context, trades []*entity.ConsumeTrade, deposit model.PayMetVo) (err error) {
	now := gtime.Now()
	for _, trade := range trades {
		orderId := trade.OrderId

		var tradeData do.ConsumeTrade
		tradeData.PaymentChannelId = deposit.PaymentChannelId

		tradeData.OrderCommissionFee = 0
		tradeData.TradePaymentAmount = trade.TradePaymentAmount
		tradeData.TradeAmount = trade.TradePaymentAmount
		tradeData.TradeDiscount = 0
		_, errConsumeTrade := dao.ConsumeTrade.Edit(ctx, trade.ConsumeTradeId, &tradeData)
		if errConsumeTrade != nil {
			return errConsumeTrade
		}

		// 写入流水记录
		record := do.ConsumeRecord{
			OrderId:             trade.OrderId,
			UserId:              trade.BuyerId,
			UserNickname:        "",
			StoreId:             trade.BuyerStoreId,
			ChainId:             0,
			RecordTotal:         trade.TradePaymentAmount,
			RecordMoney:         trade.TradePaymentAmount,
			RecordCommissionFee: 0,
			RecordDate:          now,
			RecordYear:          now.Format("Y"),
			RecordMonth:         now.Format("n"),
			RecordDay:           now.Format("j"),
			RecordTitle:         trade.TradeTitle,
			RecordDesc:          trade.TradeDesc,
			RecordTime:          now.UnixMilli(),
			TradeTypeId:         trade.TradeTypeId,
			PaymentMetId:        deposit.PaymentMetId,
			PaymentTypeId:       deposit.PaymentTypeId,
			PaymentChannelId:    deposit.PaymentChannelId,
		}
		//1. 买家流水及订单扣除
		_, errConsumeRecord := dao.ConsumeRecord.Add(ctx, &record)
		if errConsumeRecord != nil {
			return errConsumeRecord
		}

		_, errOrderInfo := dao.OrderInfo.Edit(ctx, orderId, &do.OrderInfo{
			PaymentTypeId: deposit.PaymentTypeId,
		})
		if errOrderInfo != nil {
			return errOrderInfo
		}

		_, errSetPaidYes := service.Order().SetPaidYes(ctx, orderId)
		if errSetPaidYes != nil {
			return errSetPaidYes
		}
	}

	return
}

// DeliveryPay 货到付款支付，主要处理订单状态，
func (s *sConsumeTrade) DeliveryPay(ctx context.Context, ids string, deposit model.PayMetVo) (out *model.ProcessPayOutput, err error) {
	storeId := service.BizCtx().GetStoreId(ctx)

	err = dao.ConsumeTrade.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		splitOrder := gstr.Split(ids, ",")
		trades, err := dao.ConsumeTrade.Find(ctx, &ml.BaseList{
			WhereExt: []*ml.WhereExt{{
				Column: dao.ConsumeTrade.Columns().TradeIsPaid,
				Val:    consts.ORDER_PAID_STATE_YES,
				Symbol: ml.NE,
			}},
		}, &do.ConsumeTrade{OrderId: splitOrder, BuyerStoreId: storeId},
		)
		if err != nil || len(trades) == 0 || len(trades) != len(splitOrder) {
			g.Log().Warning(ctx, "订单已支付或者不存在", err, "trades", len(trades))
			return gerror.New("订单已支付或者不存在")
		}

		return s.transactionDeliveryPay(ctx, trades, deposit)
	})
	if err != nil {
		return nil, err
	}
	return &model.ProcessPayOutput{Paid: true}, nil
}

// OffLinePay 线下支付
func (s *sConsumeTrade) OffLinePay(ctx context.Context, ids string, deposit model.PayMetVo) (out *model.ProcessPayOutput, err error) {
	storeId := service.BizCtx().GetStoreId(ctx)

	err = dao.ConsumeTrade.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		splitOrder := gstr.Split(ids, ",")
		trades, err := dao.ConsumeTrade.Find(ctx, &ml.BaseList{
			WhereExt: []*ml.WhereExt{{
				Column: dao.ConsumeTrade.Columns().TradeIsPaid,
				Val:    consts.ORDER_PAID_STATE_YES,
				Symbol: ml.NE,
			}},
		}, &do.ConsumeTrade{OrderId: splitOrder, BuyerStoreId: storeId},
		)
		if err != nil || len(trades) == 0 || len(trades) != len(splitOrder) {
			g.Log().Warning(ctx, "订单已支付或者不存在", err, "trades", len(trades))
			return gerror.New("订单已支付或者不存在")
		}

		return s.transactionDeliveryPay(ctx, trades, deposit)
	})
	if err != nil {
		return nil, err
	}
	return &model.ProcessPayOutput{Paid: true}, nil
}

// OffLineBankPay 供应商线下银行支付
func (s *sConsumeTrade) OffLineBankPay(ctx context.Context, in *model.SellerPayMetVo) (out *model.ProcessPayOutput, err error) {
	storeId := service.BizCtx().GetStoreId(ctx)

	err = dao.ConsumeTrade.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		trades, err := dao.ConsumeTrade.Find(ctx, &ml.BaseList{
			WhereExt: []*ml.WhereExt{{
				Column: dao.ConsumeTrade.Columns().TradeIsPaid,
				Val:    consts.ORDER_PAID_STATE_YES,
				Symbol: ml.NE,
			}},
		}, &do.ConsumeTrade{OrderId: in.OrderId, StoreId: storeId},
		)
		if err != nil || len(trades) == 0 || len(trades) != len(in.OrderId) {
			g.Log().Warning(ctx, "订单已支付或者不存在", err, "trades", len(trades))
			return gerror.New("订单已支付或者不存在")
		}

		return s.transactionSellerOffLinePay(ctx, trades, in)
	})
	if err != nil {
		return nil, err
	}
	return &model.ProcessPayOutput{Paid: true}, nil
}

// OffLineCashPay 供应商线下现金支付
func (s *sConsumeTrade) OffLineCashPay(ctx context.Context, in *model.SellerPayMetVo) (out *model.ProcessPayOutput, err error) {
	storeId := service.BizCtx().GetStoreId(ctx)

	err = dao.ConsumeTrade.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		trades, err := dao.ConsumeTrade.Find(ctx, &ml.BaseList{
			WhereExt: []*ml.WhereExt{{
				Column: dao.ConsumeTrade.Columns().TradeIsPaid,
				Val:    consts.ORDER_PAID_STATE_YES,
				Symbol: ml.NE,
			}},
		}, &do.ConsumeTrade{OrderId: in.OrderId, StoreId: storeId},
		)
		if err != nil || len(trades) == 0 || len(trades) != len(in.OrderId) {
			g.Log().Warning(ctx, "订单已支付或者不存在", err, "trades", len(trades))
			return gerror.New("订单已支付或者不存在")
		}

		return s.transactionSellerOffLinePay(ctx, trades, in)
	})
	if err != nil {
		return nil, err
	}
	return &model.ProcessPayOutput{Paid: true}, nil
}

// transactionSellerOffLinePay 在事务中处理货到付款支付
func (s *sConsumeTrade) transactionSellerOffLinePay(ctx context.Context, trades []*entity.ConsumeTrade, in *model.SellerPayMetVo) (err error) {

	for _, trade := range trades {
		orderId := trade.OrderId

		var tradeData do.ConsumeTrade
		tradeData.PaymentChannelId = in.PaymentChannelId

		tradeData.OrderCommissionFee = 0
		tradeData.TradePaymentAmount = trade.TradePaymentAmount
		tradeData.TradeAmount = trade.TradePaymentAmount
		tradeData.TradeDiscount = 0
		tradeData.TradeIsPaid = consts.ORDER_PAID_STATE_YES
		tradeData.TradePaidTime = gtime.Now().UnixMilli()
		_, errConsumeTrade := dao.ConsumeTrade.Edit(ctx, trade.ConsumeTradeId, &tradeData)
		if errConsumeTrade != nil {
			return errConsumeTrade
		}

		// 写入流水记录
		record := do.ConsumeRecord{
			OrderId:             trade.OrderId,
			UserId:              trade.BuyerId,
			UserNickname:        "",
			StoreId:             trade.BuyerStoreId,
			ChainId:             0,
			RecordTotal:         trade.TradePaymentAmount,
			RecordMoney:         trade.TradePaymentAmount,
			RecordCommissionFee: 0,
			RecordDate:          in.PayTime,
			RecordYear:          in.PayTime.Format("Y"),
			RecordMonth:         in.PayTime.Format("n"),
			RecordDay:           in.PayTime.Format("j"),
			RecordTitle:         trade.TradeTitle,
			RecordDesc:          in.PayRemark,
			RecordTime:          in.PayTime.UnixMilli(),
			TradeTypeId:         trade.TradeTypeId,
			PaymentMetId:        in.PaymentMetId,
			PaymentTypeId:       in.PaymentTypeId,
			PaymentChannelId:    in.PaymentChannelId,
		}
		//1. 买家流水及订单扣除
		_, errConsumeRecord := dao.ConsumeRecord.Add(ctx, &record)
		if errConsumeRecord != nil {
			return errConsumeRecord
		}

		_, errOrderInfo := dao.OrderInfo.Edit(ctx, orderId, &do.OrderInfo{
			PaymentTypeId: in.PaymentTypeId,
		})
		if errOrderInfo != nil {
			return errOrderInfo
		}

		_, errSetPaidYes := service.Order().SetOnlyPaidYes(ctx, orderId, in.PayTime)
		if errSetPaidYes != nil {
			return errSetPaidYes
		}
	}

	return
}
