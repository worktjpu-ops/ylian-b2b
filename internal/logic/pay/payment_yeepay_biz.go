package pay

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gutil"
	"github.com/shopspring/decimal"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/dao/global"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
	yopconsts "yinglianai.com/utility/yeepay/consts"
)

// TradeDivideEntity 分账相关订单
type TradeDivideEntity struct {
	Trade         *entity.ConsumeTrade
	OrderInfo     *entity.OrderInfo
	OrderData     *entity.OrderData
	Merchant      *entity.YeepayMerchant
	StoreBankCard *entity.StoreBankCard
	NeedDivide    bool
	Amount        float64
}

func (s *sPaymentYop) getDivideOrder(ctx context.Context, orderIds []string) ([]*TradeDivideEntity, error) {
	var trades []*TradeDivideEntity
	err := dao.ConsumeTrade.Ctx(ctx).
		Fields(
			dao.ConsumeTrade.Columns().OrderId,
			dao.ConsumeTrade.Columns().StoreId,
			dao.ConsumeTrade.Columns().TradeTypeId,
			dao.ConsumeTrade.Columns().PaymentChannelId,
			dao.ConsumeTrade.Columns().TradePaymentAmount,
			dao.ConsumeTrade.Columns().OrderCommissionFee,
			dao.ConsumeTrade.Columns().TradeAmount,
		).
		WhereIn(dao.ConsumeTrade.Columns().OrderId, orderIds).
		ScanList(&trades, "Trade")
	if err != nil {
		return nil, err
	}
	if len(trades) == 0 {
		return nil, nil
	}

	// 还款订单找到原始订单
	if trades[0].Trade.TradeTypeId == consts.TRADE_TYPE_REPAYMENT {
		var repayment *entity.ConsumeRepayment
		err = dao.ConsumeRepayment.Ctx(ctx).Where(dao.ConsumeRepayment.Columns().CtrId, trades[0].Trade.OrderId).Scan(&repayment)
		if err != nil || repayment == nil {
			return nil, err
		}
		trades = trades[:0]
		err = dao.ConsumeTrade.Ctx(ctx).
			Fields(
				dao.ConsumeTrade.Columns().OrderId,
				dao.ConsumeTrade.Columns().StoreId,
				dao.ConsumeTrade.Columns().TradeTypeId,
				dao.ConsumeTrade.Columns().TradePaymentAmount,
				dao.ConsumeTrade.Columns().OrderCommissionFee,
				dao.ConsumeTrade.Columns().TradeAmount,
			).
			WhereIn(dao.ConsumeTrade.Columns().OrderId, strings.Split(repayment.OrderIds, ",")).
			ScanList(&trades, "Trade")
		if err != nil {
			return nil, err
		}
	}
	// 非购物的不符合分账要求
	if trades[0].Trade.TradeTypeId != consts.TRADE_TYPE_SHOPPING {
		return nil, nil
	}
	err = dao.YeepayMerchant.Ctx(ctx).
		WhereIn(dao.YeepayMerchant.Columns().StoreId, gdb.ListItemValuesUnique(trades, "Trade", "StoreId")).
		ScanList(&trades, "Merchant", "Trade", "StoreId:StoreId")
	if err != nil {
		return nil, err
	}
	err = dao.StoreBankCard.Filter(ctx, nil, &do.StoreBankCard{
		StoreId:                 gdb.ListItemValuesUnique(trades, "Trade", "StoreId"),
		SettlementAccountTypeId: consts.SettlementAccountTypeBalance,
		TypeId:                  "online",
	}).ScanList(&trades, "StoreBankCard", "Trade", "StoreId:StoreId")
	if err != nil {
		return nil, err
	}

	err = dao.OrderData.Ctx(ctx).
		Fields(
			dao.OrderData.Columns().OrderId,
			dao.OrderData.Columns().OrderItemAmount,
			//dao.OrderData.Columns().OrderRefundStatus,
			dao.OrderData.Columns().OrderRefundAgreeAmount,
			dao.OrderData.Columns().OrderCommissionFeeRefund,
			dao.OrderData.Columns().PayDiscountRatio,
			dao.OrderData.Columns().PlatformCommissionRatio,
			dao.OrderData.Columns().EpayCommissionRatio,
		).
		WhereIn(dao.OrderData.Columns().OrderId, gdb.ListItemValuesUnique(trades, "Trade", "OrderId")).
		ScanList(&trades, "OrderData", "Trade", "OrderId:OrderId")
	if err != nil {
		return nil, err
	}
	err = dao.OrderInfo.Ctx(ctx).
		Fields(
			dao.OrderInfo.Columns().OrderId,
			dao.OrderInfo.Columns().OrderLockStatus,
			dao.OrderInfo.Columns().OrderIsSettlemented,
			//dao.OrderInfo.Columns().OrderFxIsSettlemented,
			//dao.OrderInfo.Columns().OrderFxSettlementTime,
		).
		WhereIn(dao.OrderInfo.Columns().OrderId, gdb.ListItemValuesUnique(trades, "Trade", "OrderId")).
		ScanList(&trades, "OrderInfo", "Trade", "OrderId:OrderId")
	if err != nil {
		return nil, err
	}

	return trades, nil
}

// CreateProfitSharingOrder 创建分账订单
func (s *sPaymentYop) CreateProfitSharingOrder(ctx context.Context, in *model.ApplyTradeDivideInput) error {
	var (
		parentMerchantNo   = s.parentMerchantNo(ctx)
		needUpdateOrderIds []string
	)

	trades, err := s.getDivideOrder(ctx, strings.Split(in.OrderIds, ","))
	if err != nil {
		return err
	}
	if len(trades) == 0 {
		g.Log().Info(ctx, "ApplyTradeDivide query is zero", in)
		return nil
	}
	client, err := s.GetClient(ctx)
	if err != nil {
		glog.Error(ctx, err)
		return gerror.NewCode(gcode.New(http.StatusInternalServerError, "服务器错误请联系客服", nil))
	}
	queryOrder, err := client.QueryOrder(ctx, g.Map{"merchantNo": parentMerchantNo, "orderId": in.CombineId})
	if err != nil {
		glog.Error(ctx, "ApplyTradeDivide QueryOrder :", err)
		return gerror.New("查询订单信息失败，请联系客服")
	}
	// 订单还未清算，不能分账
	if queryOrder.ClearStatus != "SUCCESS" {
		g.Log().Info(ctx, "Order is not ClearStatus :", in)
		return nil
	}
	// 剩下可分账金额，包含手续费，方便计算
	//settleAmount := decimal.NewFromFloat(queryOrder.YpSettleAmount).Add(decimal.NewFromFloat(queryOrder.MerchantFee))
	lockTotal := 0

	for _, trade := range trades {
		amount := trade.Trade.TradeAmount
		// 跳过正在售后的订单
		if trade.OrderInfo.OrderLockStatus {
			lockTotal++
			continue
		}
		// 已经结算的
		if trade.OrderInfo.OrderIsSettlemented {
			continue
		}
		// 发生过退款
		refundAgreeAmountNotFee := decimal.NewFromFloat(trade.OrderData.OrderRefundAgreeAmount).
			Sub(decimal.NewFromFloat(trade.OrderData.OrderCommissionFeeRefund))
		if trade.OrderData.OrderRefundAgreeAmount > 0 {
			// 重新计算实际该分账金额
			amount, _ = decimal.NewFromFloat(trade.Trade.TradeAmount).Sub(refundAgreeAmountNotFee).Float64()
		}
		// 已经退款完了，直接结算
		if decimal.NewFromFloat(trade.Trade.TradeAmount).Equal(refundAgreeAmountNotFee) {
			needUpdateOrderIds = append(needUpdateOrderIds, trade.Trade.OrderId)
			continue
		}

		// 跳过没有分账账号的
		if trade.StoreBankCard == nil {
			// 支付已经限制不允许下单了，这里应该是不存在的
			return gerror.New("余额账户未注册")
		}
		needUpdateOrderIds = append(needUpdateOrderIds, trade.Trade.OrderId)
		trade.NeedDivide = true
		trade.Amount = amount // 最终金额
	}

	// 没有需要分账的
	if len(needUpdateOrderIds) == 0 {
		return nil
	}

	err = dao.ConsumeDeposit.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		_, err = dao.OrderInfo.Ctx(ctx).
			WhereIn(dao.OrderInfo.Columns().OrderId, needUpdateOrderIds).
			Update(&do.OrderInfo{
				OrderIsSettlemented:   true,
				OrderSettlementTime:   gtime.Now(),
				OrderFxIsSettlemented: true,
				OrderFxSettlementTime: gtime.Now(),
			})
		if err != nil {
			return err
		}
		// 添加店铺资源
		for _, trade := range trades {
			if !trade.NeedDivide {
				continue
			}
			record, bankErr := dao.StoreBankCard.TransferFromFrozen(ctx, trade.StoreBankCard, trade.Amount)
			if bankErr != nil {
				return bankErr
			}

			record.OrderId = trade.Trade.OrderId
			record.UserId = consts.ADMIN_PLANTFORM_USERID
			record.UserNickname = "系统管理员"
			record.StoreId = trade.Trade.StoreId
			record.RecordTitle = "订单结算"
			record.TradeTypeId = consts.TradeTypeSettlement
			record.PaymentMetId = consts.PAYMENT_MET_MONEY
			record.PaymentTypeId = consts.PAYMENT_TYPE_ONLINE
			record.PaymentChannelId = trade.Trade.PaymentChannelId

			_, errRecord := dao.ConsumeRecord.Add(ctx, record)
			if errRecord != nil {
				return errRecord
			}
		}
		if lockTotal == 0 {
			_, err := dao.ConsumeDeposit.Ctx(ctx).Where(dao.ConsumeDeposit.Columns().DepositNo, in.CombineId).
				Update(&do.ConsumeDeposit{DepositReview: true})
			if err != nil {
				return err
			}
		}
		return nil
	})
	return err
}

// ApplyTradeDivide 对订单进行分账
func (s *sPaymentYop) ApplyTradeDivide(ctx context.Context, in *model.ApplyTradeDivideInput) error {
	var (
		divideDetail       = make([]g.Map, 0)
		tradeDivideMap     = make(map[string]*do.YeepayTradeDivide)
		parentMerchantNo   = s.parentMerchantNo(ctx)
		divideRequestId    = service.NumberSeq().GenSeqNo(ctx, consts.SeqTypeDivideOrder)
		needUpdateOrderIds []string
	)

	trades, err := s.getDivideOrder(ctx, strings.Split(in.OrderIds, ","))
	if err != nil {
		return err
	}
	if len(trades) == 0 {
		g.Log().Info(ctx, "ApplyTradeDivide query is zero", in)
		return nil
	}
	client, err := s.GetClient(ctx)
	if err != nil {
		glog.Error(ctx, err)
		return gerror.NewCode(gcode.New(http.StatusInternalServerError, "服务器错误请联系客服", nil))
	}
	queryOrder, err := client.QueryOrder(ctx, g.Map{"merchantNo": parentMerchantNo, "orderId": in.CombineId})
	if err != nil {
		glog.Error(ctx, "ApplyTradeDivide QueryOrder :", err)
		return gerror.New("查询订单信息失败，请联系客服")
	}
	// 无需分账
	if queryOrder.FundProcessType != yopconsts.FundProcessTypeDelaySettle {
		_, err = dao.ConsumeDeposit.EditWhere(ctx, nil, &do.ConsumeDeposit{DepositReview: true}, &do.ConsumeDeposit{DepositNo: in.CombineId})
		return err
	}
	// 订单还未清算，不能分账
	if queryOrder.ClearStatus != "SUCCESS" {
		g.Log().Info(ctx, "Order is not ClearStatus :", in)
		return nil
	}
	// 剩下可分账金额，包含手续费，方便计算
	//settleAmount := decimal.NewFromFloat(queryOrder.YpSettleAmount).Add(decimal.NewFromFloat(queryOrder.MerchantFee))
	lockTotal := 0

	for _, trade := range trades {
		amount := trade.Trade.TradeAmount
		// 跳过正在售后的订单
		if trade.OrderInfo.OrderLockStatus {
			lockTotal++
			continue
		}
		// 已经结算的
		if trade.OrderInfo.OrderIsSettlemented {
			continue
		}
		// 发生过退款
		refundAgreeAmountNotFee := decimal.NewFromFloat(trade.OrderData.OrderRefundAgreeAmount).
			Sub(decimal.NewFromFloat(trade.OrderData.OrderCommissionFeeRefund))
		if trade.OrderData.OrderRefundAgreeAmount > 0 {
			// 重新计算实际该分账金额
			amount, _ = decimal.NewFromFloat(trade.Trade.TradeAmount).Sub(refundAgreeAmountNotFee).Float64()
		}
		// 已经退款完了，直接结算
		if decimal.NewFromFloat(trade.Trade.TradeAmount).Equal(refundAgreeAmountNotFee) {
			needUpdateOrderIds = append(needUpdateOrderIds, trade.Trade.OrderId)
			continue
		}

		// 跳过没有分账账号的
		if trade.Merchant == nil {
			// 支付已经限制不允许下单了，这里应该是不存在的
			return gerror.New("分账未注册")
		}
		needUpdateOrderIds = append(needUpdateOrderIds, trade.Trade.OrderId)
		divideDetail = append(divideDetail, g.Map{
			"ledgerNo": trade.Merchant.MerchantNo,
			"amount":   amount,
		})
		tradeDivideMap[trade.Merchant.MerchantNo] = &do.YeepayTradeDivide{
			StoreId:         trade.Trade.StoreId,
			OrderId:         trade.Trade.OrderId,
			DivideRequestId: divideRequestId,
		}
	}

	// 没有需要分账的
	if len(divideDetail) == 0 {
		return nil
	}

	bm := g.Map{
		"merchantNo":      parentMerchantNo,
		"orderId":         in.CombineId,
		"uniqueOrderNo":   in.UniqueOrderNo,
		"divideRequestId": divideRequestId,
		"divideDetail":    divideDetail,
	}

	if lockTotal == 0 {
		bm["isUnfreezeResidualAmount"] = "TRUE"
	}

	tradeDivide, err := client.ApplyTradeDivide(ctx, bm)
	if err != nil {
		glog.Error(ctx, "ApplyTradeDivide:", err)
		return gerror.NewCode(gcode.New(http.StatusInternalServerError, "服务器错误，请联系客服", nil))
	}
	if tradeDivide.Status == "FAIL" {
		return gerror.NewCode(gcode.New(http.StatusInternalServerError, "分账失败，请联系客服", nil))
	}
	var details []g.Map
	err = json.Unmarshal([]byte(tradeDivide.DivideDetail), &details)
	if err != nil {
		g.Log().Errorf(ctx, "json.Unmarshal: %v, err %s", tradeDivide.DivideDetail, err)
		return err
	}
	for _, item := range details {
		merchantNo, ok := item["ledgerNo"].(string)
		if !ok {
			g.Log().Errorf(ctx, "ledgerNo not string %#v", item["ledgerNo"])
			continue
		}
		if merchantNo == s.merchantNo(ctx) {
			tradeDivideMap[s.merchantNo(ctx)] = &do.YeepayTradeDivide{
				StoreId:         1000,
				OrderId:         in.CombineId,
				DivideRequestId: divideRequestId,
			}
		}

		tradeDivideMap[merchantNo].MerchantNo = merchantNo
		tradeDivideMap[merchantNo].Amount = item["amount"]
		tradeDivideMap[merchantNo].DivideDetailNo = item["divideDetailNo"]
		tradeDivideMap[merchantNo].DivideDetail = tradeDivide.DivideDetail
		tradeDivideMap[merchantNo].Status = tradeDivide.Status
		tradeDivideMap[merchantNo].YopCreateDate = tradeDivide.CreateDate
		tradeDivideMap[merchantNo].YopDivideSuccessDate = tradeDivide.DivideSuccessDate
	}
	// 在事务中处理 http 是非常耗时的
	err = dao.YeepayTradeDivide.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		_, iErr := dao.YeepayTradeDivide.Ctx(ctx).Insert(gutil.Values(tradeDivideMap))

		if iErr != nil {
			return iErr
		}
		_, err = dao.OrderInfo.Ctx(ctx).
			WhereIn(dao.OrderInfo.Columns().OrderId, needUpdateOrderIds).
			Update(&do.OrderInfo{
				OrderIsSettlemented:   true,
				OrderSettlementTime:   gtime.Now(),
				OrderFxIsSettlemented: true,
				OrderFxSettlementTime: gtime.Now(),
			})
		if err != nil {
			return err
		}
		// 添加店铺资源
		for _, divide := range tradeDivideMap {
			_, err = dao.StoreResource.Ctx(ctx).
				Where(dao.StoreResource.Columns().StoreId, divide.StoreId).
				Increment(dao.StoreResource.Columns().UserMoney, divide.Amount)
			if err != nil {
				return err
			}
		}
		if lockTotal == 0 {
			_, err := dao.ConsumeDeposit.Ctx(ctx).Where(dao.ConsumeDeposit.Columns().DepositNo, in.CombineId).
				Update(&do.ConsumeDeposit{DepositReview: true})
			if err != nil {
				return err
			}
		}
		return nil
	})

	if err != nil {
		g.Log().Errorf(ctx, "error %#v , %#v", tradeDivide, in)
	}
	return err
}

func (s *sPaymentYop) QueryAccountBook(ctx context.Context, accountBookNo string) (out *model.YopAccountBookOutput, err error) {
	client, err := s.GetClient(ctx)
	if err != nil {
		g.Log().Error(ctx, "QueryAccountBook GetClient", err)
		return nil, gerror.NewCode(gcode.New(http.StatusInternalServerError, "服务器错误请联系客服", nil))
	}
	bm := map[string]any{
		"parentMerchantNo":      s.parentMerchantNo(ctx),
		"merchantNo":            s.merchantNo(ctx),
		"merchantAccountBookNo": accountBookNo,
	}
	accountBook, err := client.QueryAccountBook(ctx, bm)
	if err != nil {
		g.Log().Error(ctx, "QueryAccountBook", err)
		return nil, gerror.NewCode(gcode.New(http.StatusInternalServerError, "查询余额失败", nil))
	}
	out = (*model.YopAccountBookOutput)(accountBook)
	return out, nil
}

// QueryAccountBalance 查询余额
func (s *sPaymentYop) QueryAccountBalance(ctx context.Context, merchantNo string) (out float64, err error) {
	client, err := s.GetClient(ctx)
	if err != nil {
		g.Log().Error(ctx, "QueryAccountBalance GetClient", err)
		return 0, gerror.NewCode(gcode.New(http.StatusInternalServerError, "服务器错误请联系客服", nil))
	}
	if merchantNo == "" {
		merchantNo = s.merchantNo(ctx)
	}
	accountBalance, err := client.QueryAccountBalance(ctx, merchantNo)
	if err != nil {
		g.Log().Error(ctx, "QueryAccountBalance", err)
		return 0, gerror.NewCode(gcode.New(http.StatusInternalServerError, "查询余额失败", nil))
	}
	if accountBalance.AccountStatus != "AVAILABLE" {
		return 0, gerror.New("账户异常，请稍后再试")
	}
	return accountBalance.Balance, nil
}

// QueryAccountInfo 查询余额
func (s *sPaymentYop) QueryAccountInfo(ctx context.Context, merchantNo string) (out *model.YopAccountInfoOutput, err error) {
	client, err := s.GetClient(ctx)
	if err != nil {
		g.Log().Error(ctx, "QueryAccountInfo GetClient", err)
		return nil, gerror.NewCode(gcode.New(http.StatusInternalServerError, "服务器错误请联系客服", nil))
	}
	accountInfo, err := client.QueryAccountInfo(ctx, merchantNo)
	if err != nil {
		g.Log().Error(ctx, "QueryAccountInfo", err)
		return nil, gerror.NewCode(gcode.New(http.StatusInternalServerError, "查询余额失败", nil))
	}
	out = (*model.YopAccountInfoOutput)(accountInfo)
	return out, nil
}

// getLastRefundableTrade 查询可退款的订单
func (s *sPaymentYop) getLastRefundableTrade(ctx context.Context, storeId uint, start int) (*entity.ConsumeDeposit, error) {
	var trade *entity.ConsumeDeposit
	var err error
	subQuery := dao.ConsumeTrade.Ctx(ctx).
		Fields(dao.ConsumeTrade.Columns().OrderId).
		Where(dao.ConsumeTrade.Columns().BuyerStoreId, storeId).
		Where(dao.ConsumeTrade.Columns().TradeTypeId, consts.TRADE_TYPE_DEPOSIT).
		Where(dao.ConsumeTrade.Columns().TradeIsPaid, consts.ORDER_PAID_STATE_YES).
		OrderDesc(dao.ConsumeTrade.Columns().CreatedAt).
		Offset(start).
		Limit(1)

	// 充值订单不支持合并支付，可直接查找对应的支付记录
	err = dao.ConsumeDeposit.Ctx(ctx).
		Fields(
			dao.ConsumeDeposit.Columns().OrderId,
			dao.ConsumeDeposit.Columns().DepositOtherTradeNo,
			dao.ConsumeDeposit.Columns().DepositNotifyType,
		).
		WhereIn(dao.ConsumeDeposit.Columns().OrderId, subQuery).
		Scan(&trade)
	return trade, err
}

// RefundBalance 余额提现（退款实现）
// 1. 查询还有余额是否满足退款
// 2. 查询历史充值订单
// 3. 这个订单是否满足退款金额，否则重复2
// 4. 退款
func (s *sPaymentYop) RefundBalance(ctx context.Context, in *model.YopRefundBalanceInput) (out *model.YopRefundBalanceOutput, err error) {
	// todo 应该限制正常进行中的退款，防止重复发起退款
	resource, err := dao.StoreResource.GetBuyerResource(ctx, in.StoreId)
	if err != nil {
		g.Log().Warning(ctx, "RefundBalance GetBuyerResource", err)
		return nil, gerror.New("查询余额异常，请稍后再试")
	}
	// todo 可以先冻结钱后退款
	if resource.YopBalance < in.Amount {
		return nil, gerror.New("申请退款金额不能大于当前余额")
	}

	withdrawId := service.NumberSeq().GenSeqNo(ctx, consts.SeqTypeWithdraw)
	_, err = dao.WalletOrder.Ctx(ctx).Insert(do.WalletOrder{
		StoreId:       in.StoreId,
		UserId:        in.UserId,
		TradeTypeId:   consts.TRADE_TYPE_WITHDRAW,
		OrderId:       withdrawId,
		Amount:        in.Amount,
		Title:         "余额提现",
		WithdrawState: consts.WithdrawApplicationStatusApproved,
	})
	if err != nil {
		g.Log().Error(ctx, "WalletOrder Insert", err)
		return nil, gerror.New("申请提现失败，请稍后再试")
	}

	client, err := s.GetClient(ctx)
	if err != nil {
		g.Log().Error(ctx, "QueryAccountInfo GetClient", err)
		return nil, gerror.NewCode(gcode.New(http.StatusInternalServerError, "服务器错误请联系客服", nil))
	}
	// 待退金额
	refundAmount := decimal.NewFromFloat(in.Amount)
	// 最多查询最近的 N 个充值订单进行退款，超过的找客服吧
	for i := 0; i < 10; i++ {
		trade, err := s.getLastRefundableTrade(ctx, in.StoreId, i)
		if err != nil {
			return nil, err
		}
		if trade.DepositNotifyType != "yop" {
			return nil, gerror.New("非易宝充值订单，不支持退款")
		}
		yopOrder, err := client.QueryOrder(ctx, g.Map{
			"parentMerchantNo": s.parentMerchantNo(ctx),
			"merchantNo":       s.merchantNo(ctx),
			"orderId":          trade.OrderId,
		})
		if err != nil {
			return nil, err
		}

		// 当前订单能退的金额为？
		curAmount := decimal.NewFromFloat(yopOrder.PayAmount).Sub(decimal.NewFromFloat(yopOrder.TotalRefundAmount))
		if curAmount.IsZero() {
			continue
		}
		needRefundAmount := refundAmount
		if needRefundAmount.Cmp(curAmount) >= 0 {
			needRefundAmount = curAmount
			refundAmount = refundAmount.Sub(curAmount)
		} else {
			refundAmount = refundAmount.Sub(needRefundAmount)
		}

		refundRequestNo := service.NumberSeq().GenSeqNo(ctx, consts.SeqTypeRefund)
		withdrawRecord := do.WalletWithdrawRecord{
			StoreId:         in.StoreId,
			WithdrawId:      withdrawId,
			OrderId:         trade.OrderId,
			RefundRequestId: refundRequestNo,
			Amount:          needRefundAmount.String(),
			State:           consts.WithdrawApplicationStatusFailed,
		}
		bm := g.Map{
			"parentMerchantNo": s.parentMerchantNo(ctx),
			"merchantNo":       s.merchantNo(ctx),
			"orderId":          trade.OrderId,
			"refundRequestId":  refundRequestNo,
			"refundAmount":     needRefundAmount.String(),
			"description":      "颖链平台退款",
			"notifyUrl":        fmt.Sprintf("https://%s%s", global.BuyerDomain, "/b/v1/pay/yop_notify/callback/balance/refund"),
		}

		refundTrade, err := client.TradeRefund(ctx, bm)
		if err != nil {
			g.Log().Error(ctx, "RefundBalance RefundAccountBook", err)
			_, _ = dao.WalletWithdrawRecord.Ctx(ctx).InsertAndGetId(withdrawRecord)
			return nil, gerror.New("退款失败，请稍后再试")
		}

		withdrawRecord.State = yopRefundStatus2MyStatus(refundTrade.Status)
		withdrawRecord.OtherRefundNo = refundTrade.UniqueRefundNo
		_, err = dao.WalletWithdrawRecord.Ctx(ctx).InsertAndGetId(withdrawRecord)
		if err != nil {
			return nil, err
		}
		// FAIL 一定是失败的，CANCEL 退款关闭 PROCESSING 退款处理中 SUCCESS：退款成功
		if refundTrade.Status == "FAIL" {
			return nil, gerror.New("处理退款失败，请稍后再试")
		}

		if refundAmount.Equal(decimal.Zero) {
			break
		}
	}
	if !refundAmount.Equal(decimal.Zero) {
		return nil, gerror.New("处理退款失败，请联系客服处理")
	}
	return nil, nil
}

func yopRefundStatus2MyStatus(status string) int {
	switch status {
	case "PROCESSING":
		return consts.WithdrawApplicationStatusProcessing
	case "SUCCESS":
		return consts.WithdrawApplicationStatusCompleted
	case "CANCEL":
		return consts.WithdrawApplicationStatusCancelled
	case "SUSPEND", "FAIL":
		return consts.WithdrawApplicationStatusFailed
	default:
		return consts.WithdrawApplicationStatusPending
	}
}

// refundOrderEntity 分账相关订单
type refundOrderEntity struct {
	Trade       *entity.ConsumeTrade
	Deposit     *entity.ConsumeDeposit
	OrderInfo   *entity.OrderInfo
	OrderData   *entity.OrderData
	TradeDivide *entity.YeepayTradeDivide
}

// getRefundOrder 获取退款订单信息
func (s *sPaymentYop) getRefundOrder(ctx context.Context, in *model.YopRefundOrderInput) (*refundOrderEntity, error) {
	orderEntity := &refundOrderEntity{}
	tradeErr := dao.ConsumeTrade.Ctx(ctx).
		Fields(
			dao.ConsumeTrade.Columns().OrderId,
			dao.ConsumeTrade.Columns().TradePaymentAmount,
			dao.ConsumeTrade.Columns().TradeAmount,
			dao.ConsumeTrade.Columns().OrderCommissionFee,
		).
		Where(dao.ConsumeTrade.Columns().StoreId, in.StoreId).
		//Where(dao.ConsumeTrade.Columns().TradeTypeId, consts.TRADE_TYPE_SHOPPING).
		Where(dao.ConsumeTrade.Columns().TradeIsPaid, consts.ORDER_PAID_STATE_YES).
		Where(dao.ConsumeTrade.Columns().OrderId, in.OrderId).
		Scan(&orderEntity.Trade)
	if tradeErr != nil {
		return nil, tradeErr
	}
	if orderEntity.Trade == nil {
		return nil, gerror.New("交易订单不存在，退款失败")
	}

	realOrderId := in.OrderId
	if in.CtcId != "" {
		realOrderId = in.CtcId
	} else if in.CtrId != "" {
		realOrderId = in.CtrId
	}
	// 多个订单是可以被合并支付的
	depositErr := dao.ConsumeDeposit.Ctx(ctx).
		Fields(
			dao.ConsumeDeposit.Columns().DepositNo,
			dao.ConsumeDeposit.Columns().OrderId,
			dao.ConsumeDeposit.Columns().DepositOtherTradeNo,
			dao.ConsumeDeposit.Columns().DepositNotifyType,
			dao.ConsumeDeposit.Columns().DepositReview,
		).
		Where(dao.ConsumeDeposit.Columns().DepositNo, realOrderId).
		Where(dao.ConsumeDeposit.Columns().DepositNotifyType, "yop").
		Scan(&orderEntity.Deposit)

	if depositErr != nil {
		return nil, depositErr
	}
	if orderEntity.Deposit == nil {
		return nil, gerror.New("订单的支付记录不存在")
	}

	infoErr := dao.OrderInfo.Ctx(ctx).
		Fields(dao.OrderInfo.Columns().OrderIsSettlemented).
		Where(dao.OrderInfo.Columns().OrderId, in.OrderId).
		Scan(&orderEntity.OrderInfo)
	if infoErr != nil {
		return nil, infoErr
	}

	dataErr := dao.OrderData.Ctx(ctx).
		Fields(
			dao.OrderData.Columns().OrderItemAmount,
			dao.OrderData.Columns().OrderRefundStatus,
			dao.OrderData.Columns().OrderRefundAgreeAmount,
			dao.OrderData.Columns().OrderCommissionFee,
			dao.OrderData.Columns().OrderCommissionFeeRefund,
		).
		Where(dao.OrderData.Columns().OrderId, in.OrderId).
		Scan(&orderEntity.OrderData)
	if dataErr != nil {
		return nil, dataErr
	}
	if orderEntity.OrderInfo == nil || orderEntity.OrderData == nil {
		return nil, gerror.New("订单信息查询失败")
	}

	if orderEntity.OrderInfo.OrderIsSettlemented {
		err := dao.YeepayTradeDivide.Ctx(ctx).Where(dao.YeepayTradeDivide.Columns().OrderId, in.OrderId).
			Where(dao.YeepayTradeDivide.Columns().StoreId, in.StoreId).
			Scan(&orderEntity.TradeDivide)
		if err != nil {
			return nil, err
		}
		//if orderEntity.TradeDivide == nil {
		//	return nil, gerror.New("分账记录不存在，退款失败")
		//}
	}

	return orderEntity, nil
}

// RefundOrder 订单退款
// 1. 订单退款, 订单如果没结算，可以直接退，
// 2. 订单结算了，需要查询看供应商余额是否足够，不够的话不能退（审核也应该把关这个）
// 3. 退款成功，应该把手续费，实收款等处理
func (s *sPaymentYop) RefundOrder(ctx context.Context, in *model.YopRefundOrderInput) (out *model.YopRefundOrderOutput, err error) {
	order, err := s.getRefundOrder(ctx, in)
	if err != nil {
		return nil, err
	}
	// 剩余可退 = 总支付 - 已退金额 - 已退手续费
	// 供应商可归还金额 = 供应商 - 已退款
	remainingRefundAmount := decimal.NewFromFloat(order.Trade.TradePaymentAmount).
		Sub(decimal.NewFromFloat(order.OrderData.OrderRefundAgreeAmount))

	if remainingRefundAmount.LessThan(decimal.NewFromFloat(in.Amount)) {
		return nil, gerror.New(fmt.Sprintf("退款金额 [%.2f] 不能大于订单可退金额 [%s]", in.Amount, remainingRefundAmount))
	}

	client, err := s.GetClient(ctx)
	if err != nil {
		g.Log().Error(ctx, "QueryAccountInfo GetClient", err)
		return nil, gerror.NewCode(gcode.New(http.StatusInternalServerError, "服务器错误请联系客服", nil))
	}
	needDivideBack := false

	divideBackDetail := []g.Map{{"ledgerNo": s.merchantNo(ctx), "divBackAccountType": "DIVIDE_ACCOUNT"}}
	// 订单如果有被分账
	if order.OrderInfo.OrderIsSettlemented {
		backNeedAmount := decimal.NewFromFloat(in.Amount)

		backTotalAmount := decimal.NewFromFloat(order.Trade.TradeAmount).
			Sub(decimal.NewFromFloat(order.OrderData.OrderRefundAgreeAmount)).
			Sub(decimal.NewFromFloat(order.OrderData.OrderCommissionFeeRefund))
		if backTotalAmount.LessThan(backNeedAmount) {
			backNeedAmount = backTotalAmount
		}

		if backNeedAmount.LessThanOrEqual(decimal.Zero) {
			return nil, gerror.New("退款金额不能大于订单可退金额")
		}

		balance, resErr := dao.StoreBankCard.GetOnlineBalance(ctx, in.StoreId)
		if resErr != nil {
			return nil, resErr
		}
		if backNeedAmount.GreaterThan(decimal.NewFromFloat(balance.Balance)) {
			return nil, gerror.New("余额不足,退款失败")
		}
		if order.Deposit.DepositReview {
			divideBackDetail = divideBackDetail[:0]
		}

		backDetailAmount, _ := backNeedAmount.Float64()
		if order.TradeDivide != nil {
			divideBackDetail = append(divideBackDetail, g.Map{
				"ledgerNo":       order.TradeDivide.MerchantNo,
				"divideDetailNo": order.TradeDivide.DivideDetailNo,
				"amount":         backDetailAmount,
			})
		}
	}

	refundRequestNo := service.NumberSeq().GenSeqNo(ctx, consts.SeqTypeRefund)
	bm := g.Map{
		"parentMerchantNo": s.parentMerchantNo(ctx),
		"merchantNo":       s.merchantNo(ctx),
		"orderId":          order.Deposit.DepositNo,
		"refundRequestId":  refundRequestNo,
		"refundAmount":     in.Amount,
		"description":      "颖链平台退款",
		"notifyUrl":        fmt.Sprintf("https://%s%s", global.BuyerDomain, "/b/v1/pay/yop_notify/callback/refund"),
	}
	if needDivideBack {
		bm["divideBackDetail"] = divideBackDetail
	}

	refundTrade, err := client.TradeRefund(ctx, bm)
	if err != nil {
		g.Log().Error(ctx, "RefundBalance RefundAccountBook", err)
		return nil, gerror.New("退款失败，请稍后再试")
	}
	// FAIL 一定是失败的，CANCEL 退款关闭 PROCESSING 退款处理中 SUCCESS：退款成功
	if refundTrade.Status == "FAIL" {
		return nil, gerror.New("处理退款失败，请稍后再试")
	}
	out = &model.YopRefundOrderOutput{Result: refundTrade}
	return out, nil
}

// AccountPayOrder 付款到银行卡
func (s *sPaymentYop) AccountPayOrder(ctx context.Context, in *model.YopAccountPayOrderInput) (out *model.YopAccountPayOrderOutput, err error) {
	client, err := s.GetClient(ctx)
	if err != nil {
		g.Log().Error(ctx, "AccountPayOrder GetClient", err)
		return nil, gerror.NewCode(gcode.New(http.StatusInternalServerError, "服务器错误请联系客服", nil))
	}

	res, err := client.AccountPayOrder(ctx, g.Map{
		"parentMerchantNo":    s.parentMerchantNo(ctx),
		"merchantNo":          s.merchantNo(ctx),
		"requestNo":           in.RequestNo,
		"orderAmount":         in.OrderAmount,
		"receiveType":         in.ReceiveType,
		"receiverAccountNo":   in.ReceiverAccountNo,
		"receiverAccountName": in.ReceiverAccountName,
		"bankAccountType":     in.BankAccountType,
		"comments":            "颖链平台提现",
		//"receiptComments": "回单备注，此字段值用于显示在回单中",
		"notifyUrl": fmt.Sprintf("https://%s%s", global.BuyerDomain, "/b/v1/pay/yop_notify/callback/account/pay/order"),
	})
	if err != nil {
		g.Log().Error(ctx, "AccountPayOrder AccountPayOrder", err)
		return nil, gerror.Newf("提现失败: %s", err)
	}
	return &model.YopAccountPayOrderOutput{
		RequestNo: res.RequestNo,
		OrderNo:   res.OrderNo,
		Status:    res.Status,
	}, nil
}
