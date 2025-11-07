package pay

import (
	"context"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
)

type sStoreWallet struct{}

func (s *sStoreWallet) Get(ctx context.Context, id any) (out *entity.RechargeLevel, err error) {

	return
}

// Create 创建充值订单
func (s *sStoreWallet) Create(ctx context.Context, id any) (out *model.WalletRechargeCreateOutput, err error) {
	user := service.BizCtx().GetUser(ctx)

	rechargeLevel, err := s.GetRechargeLevel(ctx, id)
	if err != nil {
		return nil, err
	}
	// 先给他创建店铺
	accountBookNo, err := service.StoreResource().GetYopAccountBookNo(ctx, user.StoreId)
	if err != nil {
		return nil, err
	}

	rechargeId := service.NumberSeq().GenSeqNo(ctx, consts.SeqTypeRecharge)
	err = dao.WalletOrder.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		_, err = dao.WalletOrder.Ctx(ctx).Insert(do.WalletOrder{
			StoreId:         user.StoreId,
			UserId:          user.UserId,
			TradeTypeId:     consts.TRADE_TYPE_DEPOSIT,
			RechargeLevelId: rechargeLevel.RechargeLevelId,
			RechargeIsPaid:  consts.ORDER_PAID_STATE_NO,
			OrderId:         rechargeId,
			Amount:          rechargeLevel.RechargeLevelValue,
			Title:           "余额充值",
		})
		if err != nil {
			g.Log().Error(ctx, "WalletOrder Insert", err)
			return gerror.New("创建充值订单失败，请稍后再试")
		}

		consumeTradeRow := &do.ConsumeTrade{
			OrderId:                  rechargeId,
			BuyerId:                  user.UserId,
			BuyerStoreId:             user.StoreId,
			SellerId:                 0,
			StoreId:                  0,
			SubsiteId:                0,
			TradeIsPaid:              consts.ORDER_PAID_STATE_NO,
			TradeTypeId:              consts.TRADE_TYPE_DEPOSIT,
			PaymentChannelId:         0,
			TradeModeId:              2,
			OrderPaymentAmount:       rechargeLevel.RechargeLevelValue,
			OrderCommissionFee:       0,
			TradePaymentAmount:       rechargeLevel.RechargeLevelValue,
			TradePaymentMoney:        0,
			TradePaymentRechargeCard: 0,
			TradePaymentPoints:       0,
			TradePaymentCredit:       0,
			TradePaymentRedpack:      0,
			TradeDiscount:            0,
			TradeAmount:              rechargeLevel.RechargeLevelValue,
			TradeTitle:               "余额充值",
			TradeCreateTime:          time.Now().UnixNano() / int64(time.Millisecond),
		}

		if _, errConsumeTrade := service.ConsumeTrade().Add(ctx, consumeTradeRow); errConsumeTrade != nil {
			g.Log().Error(ctx, errConsumeTrade)
			return gerror.New("创建充值订单支付信息失败")
		}
		return nil
	})

	return &model.WalletRechargeCreateOutput{
		OrderId:       rechargeId,
		AccountBookNo: accountBookNo,
	}, err
}

// ListRechargeLevel 获取充值列表
func (s *sStoreWallet) ListRechargeLevel(ctx context.Context, _ *model.WalletRechargeLevelListInput,
) (out *model.WalletRechargeLevelListOutput, err error) {
	out = &model.WalletRechargeLevelListOutput{}
	err = dao.RechargeLevel.Ctx(ctx).OrderAsc(dao.RechargeLevel.Columns().RechargeLevelValue).ScanAndCount(&out.Items, &out.Records, false)
	if err != nil {
		return nil, err
	}
	return
}

// GetRechargeLevel 获取充值
func (s *sStoreWallet) GetRechargeLevel(ctx context.Context, id any) (out *entity.RechargeLevel, err error) {
	err = dao.RechargeLevel.Ctx(ctx).Where(dao.RechargeLevel.Columns().RechargeLevelId, id).Scan(&out)
	return
}

// GetBalance 获取余额
func (s *sStoreWallet) GetBalance(ctx context.Context, id uint) (out *model.WalletBalanceOutput, err error) {
	resource, err := dao.StoreResource.GetBuyerResource(ctx, id)
	if err != nil {
		return nil, err
	}
	return &model.WalletBalanceOutput{Balance: resource.YopBalance}, nil
}

// Withdraw 提现
func (s *sStoreWallet) Withdraw(ctx context.Context, in *model.WalletWithdrawInput) (out *model.WalletWithdrawOutput, err error) {
	output, err := service.PaymentYop().RefundBalance(ctx, (*model.YopRefundBalanceInput)(in))
	if err != nil {
		return nil, err
	}
	return (*model.WalletWithdrawOutput)(output), nil
}

// WithdrawRefundNotify 提现退款通知
func (s *sStoreWallet) WithdrawRefundNotify(ctx context.Context, in *model.WalletWithdrawRefundNotifyInput) error {
	var withdrawRecord *entity.WalletWithdrawRecord
	err := dao.WalletWithdrawRecord.Ctx(ctx).
		Where(dao.WalletWithdrawRecord.Columns().RefundRequestId, in.RefundResult.RefundRequestId).
		Scan(&withdrawRecord)
	if err != nil {
		return err
	}
	state := yopRefundStatus2MyStatus(in.RefundResult.Status)

	defer func() {
		needUpdate := &do.WalletWithdrawRecord{ExtInfo: string(in.NotifyContent)}
		if err == nil {
			needUpdate.State = state
		}
		// todo 这里还需更新父订单状态
		_, _err := dao.WalletWithdrawRecord.Ctx(ctx).Update(needUpdate, dao.WalletWithdrawRecord.Columns().RefundRequestId, in.RefundResult.RefundRequestId)
		if _err != nil {
			g.Log().Error(ctx, "WithdrawRefundNotify update", in.RefundResult.RefundRequestId, _err, needUpdate)
		}
	}()

	if state != consts.WithdrawApplicationStatusCompleted {
		return nil
	}

	originalTrade := &entity.ConsumeTrade{}
	err = dao.ConsumeTrade.Ctx(ctx).Where(dao.ConsumeTrade.Columns().OrderId, in.RefundResult.OrderId).Scan(&originalTrade)
	if err != nil {
		g.Log().Error(ctx, "RefundBalance ConsumeTrade scan", in.RefundResult.OrderId, err)
		return err
	}
	now := gtime.Now()
	record := &do.ConsumeRecord{
		OrderId:             originalTrade.OrderId,
		UserId:              originalTrade.BuyerId,
		UserNickname:        "",
		StoreId:             originalTrade.BuyerStoreId,
		ChainId:             originalTrade.ChainId,
		RecordTotal:         in.RefundResult.RefundAmount,
		RecordMoney:         in.RefundResult.RefundAmount,
		RecordCommissionFee: 0,
		RecordDate:          now,
		RecordYear:          now.Format("Y"),
		RecordMonth:         now.Format("n"),
		RecordDay:           now.Format("j"),
		RecordTitle:         "余额提现",
		RecordDesc:          "申请提现",
		RecordTime:          now.UnixMilli(),
		TradeTypeId:         consts.TRADE_TYPE_WITHDRAW,
		PaymentMetId:        consts.PAYMENT_MET_MONEY,
		PaymentTypeId:       consts.PAYMENT_TYPE_ONLINE,
		PaymentChannelId:    originalTrade.PaymentChannelId,
	}
	_, err = dao.ConsumeRecord.Add(ctx, record)
	if err != nil {
		g.Log().Error(ctx, "RefundBalance ConsumeRecord add", in.RefundResult.OrderId, err, record)
		return err
	}
	return nil
}

func init() {
	service.RegisterWallet(NewStoreWallet())
}

func NewStoreWallet() *sStoreWallet {
	return &sStoreWallet{}
}
