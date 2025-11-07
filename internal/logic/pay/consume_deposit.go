package pay

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/gogf/gf/v2/crypto/gmd5"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcache"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/text/gstr"
	"github.com/gogf/gf/v2/util/gutil"
	"github.com/shopspring/decimal"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/code"
	"yinglianai.com/utility/pricing"
)

type sConsumeDeposit struct{}

func init() {
	service.RegisterConsumeDeposit(NewConsumeDeposit())
}

func NewConsumeDeposit() *sConsumeDeposit {
	return &sConsumeDeposit{}
}

// Find 查询数据
func (s *sConsumeDeposit) Find(ctx context.Context, in *do.ConsumeDepositListInput) (out []*entity.ConsumeDeposit, err error) {
	out, err = dao.ConsumeDeposit.Find(ctx, &in.BaseList, in.Where)

	return out, err
}

// List 分页读取
func (s *sConsumeDeposit) List(ctx context.Context, in *do.ConsumeDepositListInput) (out *do.ConsumeDepositListOutput, err error) {
	//list, err := dao.ConsumeDeposit.List(ctx, &in.BaseList, in.Where)
	//gconv.Scan()
	return out, err
}

// Add 新增
func (s *sConsumeDeposit) Add(ctx context.Context, in *do.ConsumeDeposit) (lastInsertId int64, err error) {
	lastInsertId, err = dao.ConsumeDeposit.Add(ctx, in)
	if err != nil {
		return 0, err
	}
	return lastInsertId, err
}

// Edit 编辑
func (s *sConsumeDeposit) Edit(ctx context.Context, in *do.ConsumeDeposit) (affected int64, err error) {
	_, err = dao.ConsumeDeposit.Edit(ctx, in.DepositId, in)

	if err != nil {
		return 0, err
	}
	return
}

// Remove 删除多条记录模式
func (s *sConsumeDeposit) Remove(ctx context.Context, id any) (affected int64, err error) {

	affected, err = dao.ConsumeDeposit.Remove(ctx, id)

	if err != nil {
		return 0, err
	}

	return affected, err
}

func (s *sConsumeDeposit) getRecordFromTrade(_ context.Context, trade *entity.ConsumeTrade) *do.ConsumeRecord {
	now := gtime.Now()
	return &do.ConsumeRecord{
		OrderId:             trade.OrderId,
		UserId:              trade.BuyerId,
		UserNickname:        "",
		StoreId:             trade.BuyerStoreId,
		ChainId:             trade.ChainId,
		RecordTotal:         trade.TradePaymentAmount,
		RecordMoney:         trade.TradeAmount,
		RecordCommissionFee: trade.OrderCommissionFee,
		RecordDate:          now,
		RecordYear:          now.Format("Y"),
		RecordMonth:         now.Format("n"),
		RecordDay:           now.Format("j"),
		RecordTitle:         trade.TradeTitle,
		RecordDesc:          trade.TradeDesc,
		RecordTime:          now.UnixMilli(),
		TradeTypeId:         trade.TradeTypeId,
		PaymentMetId:        consts.PAYMENT_MET_MONEY,
		PaymentTypeId:       consts.PAYMENT_TYPE_ONLINE,
		PaymentChannelId:    trade.PaymentChannelId,
	}
}

// ProcessDeposit 处理通知回调，普通支付和充值，要做成异步处理
func (s *sConsumeDeposit) ProcessDeposit(ctx context.Context, in *model.ConsumeDepositInput) (lastInsertId int64, err error) {
	var deposit *entity.ConsumeDeposit
	deposit, err = dao.ConsumeDeposit.FindOne(ctx, nil, &do.ConsumeDeposit{DepositNo: in.DepositNo, DepositTradeNo: in.DepositTradeNo})
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return 0, err
	}
	if deposit != nil {
		return 0, errors.New("记录已经存在")
	}

	err = dao.ConsumeDeposit.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 处理回调
		// todo 开源版本不支持

		lastInsertId, err = dao.ConsumeDeposit.Add(ctx, in)
		return err
	})

	return lastInsertId, err
}

func (s *sConsumeDeposit) ProcessDepositRepayment(ctx context.Context, in *model.ConsumeDepositInput, trade *entity.ConsumeTrade) error {
	// 还款逻辑
	// todo 开源版本不支持

	return nil
}

// GetTradeNo 获取交易编号
func (s *sConsumeDeposit) GetTradeNo(ctx context.Context, orderIdList []string) (tradeNo string, err error) {
	if len(orderIdList) > 1 {
		orderIds := gstr.JoinAny(orderIdList, ",")
		tradeNo = service.NumberSeq().GenSeqNo(ctx, consts.SeqTypeCombineOrder)

		_, err = dao.ConsumeCombine.Ctx(ctx).
			OnConflict(dao.ConsumeCombine.Columns().CtcId).
			Save(&do.ConsumeCombine{CtcId: tradeNo, OrderIds: orderIds})
	} else {
		tradeNo = orderIdList[0]
	}

	return
}

// GetOrderId 根据交易编号 获取 订单编号
func (s *sConsumeDeposit) GetOrderId(ctx context.Context, tradeNo string) (orderIds string, err error) {
	consumeCombine, err := dao.ConsumeCombine.Get(ctx, tradeNo)
	if err != nil {
		return "", err
	}

	if consumeCombine != nil {
		orderIds = consumeCombine.OrderIds
	} else {
		orderIds = tradeNo
	}

	return
}

// WechatApplet 微信小程序
func (s *sConsumeDeposit) WechatApplet(ctx context.Context, in *do.ConsumeDeposit) (lastInsertId int64, err error) {

	return
}

// WechatApp App
func (s *sConsumeDeposit) WechatApp(ctx context.Context, in *do.ConsumeDeposit) (lastInsertId int64, err error) {

	return
}

// WechatJSAPI 微信JSAPI
func (s *sConsumeDeposit) WechatJSAPI(ctx context.Context, in *do.ConsumeDeposit) (lastInsertId int64, err error) {

	return
}

// OfflinePay 离线支付
func (s *sConsumeDeposit) OfflinePay(ctx context.Context, in *do.ConsumeDeposit) (lastInsertId int64, err error) {
	//lastInsertId, err = s.ProcessDeposit(ctx, in)

	//if err != nil {
	//	return 0, err
	//}

	return
}

// GetPayResult 获取支付信息
func (s *sConsumeDeposit) GetPayResult(ctx context.Context, in *model.PaymentInput) (*model.PaymentOutput, error) {
	consumeTrades, err := s.checkTrade(ctx, in)
	if err != nil {
		return nil, err
	}

	isB2b := false
	if in.PaymentChannelId == consts.PAYMENT_CHANNEL_WECHAT {
		openId := ""
		user := service.BizCtx().GetUser(ctx)
		if user != nil {
			openId = user.OpenId
		}
		if v := ctx.Value(consts.ContextWechatOpenId); v != nil {
			openId = v.(string)
		}
		if openId != "" {
			info, err := service.MiniProgram().GetRetailInfo(ctx, openId, "")
			if err == nil && len(info) > 0 {
				isB2b = true
			}
		}
	}

	var (
		titles                   []string
		accountBookNo            = ""
		tradePaymentAmount       decimal.Decimal // 付款金额
		totalOrderAmount         decimal.Decimal // 总订单饿
		totalDiscountAmount      decimal.Decimal // 总优惠金额
		updateTrades             = make([]*do.ConsumeTrade, 0)
		updateOrders             = make([]*do.OrderData, 0)
		mapOrderToTotalAmount    = map[string]decimal.Decimal{}
		mapOrderToTotalFeeAmount = map[string]decimal.Decimal{}
		paymentDiscountRules     = make([]*model.PaymentDiscountRuleVo, 0)
		mapPayActivity           = map[uint]*entity.StorePayActivity{}
	)
	var errPayActivity error
	storeIds := gutil.ListItemValuesUnique(consumeTrades, "StoreId")
	mapPayActivity, errPayActivity = dao.StorePayActivity.GetPayActivityMap(ctx, storeIds)
	if errPayActivity != nil {
		return nil, errPayActivity
	}

	for _, v := range consumeTrades {
		titles = append(titles, v.TradeTitle)
		paymentDiscount := 100.0

		if v.TradeTypeId == consts.TRADE_TYPE_DEPOSIT { // 充值订单
			if in.PaymentChannelId == consts.PAYMENT_CHANNEL_MONEY {
				return nil, gerror.New("该充值支付方式不支持")
			}
			if len(consumeTrades) > 1 {
				return nil, gerror.New("充值支付不支持联合支付")
			}
			accountBookNo, err = service.StoreResource().GetYopAccountBookNo(ctx, v.BuyerStoreId)
			if err != nil || accountBookNo == "" {
				return nil, gerror.New("获取账户信息失败，请稍后再试")
			}
			totalOrderAmount = totalOrderAmount.Add(decimal.NewFromFloat(v.OrderPaymentAmount))
			tradePaymentAmount = tradePaymentAmount.Add(decimal.NewFromFloat(v.OrderPaymentAmount))
			break
		}
		// 还款，不允许优惠
		if v.TradeTypeId == consts.TRADE_TYPE_REPAYMENT {
			mapPayActivity = nil
		}
		channel := service.StoreFee().ConvPayChannel(&model.ConvPayChannelInput{
			PaymentChannelId: in.PaymentChannelId,
			IsWechatB2B:      isB2b,
		})
		ratioCfg := &model.YlPayRatioCfg{}
		if in.DepositPaymentType == consts.PAYMENT_TYPE_ONLINE {
			ratioCfg, err = service.StoreFee().GetYlPayRatioCfg(ctx, channel, v.StoreId)
			if err != nil {
				return nil, err
			}
		}
		commissionRatio := ratioCfg.YlBaseSrvRatio
		yopTradeRate := ratioCfg.PayChannelRatio
		// 应用支付优惠，在线支付
		service.ConsumeTrade().ApplyDiscount(v, in.DepositPaymentType, commissionRatio, mapPayActivity)

		tradePaymentAmount = tradePaymentAmount.Add(decimal.NewFromFloat(v.TradePaymentAmount))
		totalOrderAmount = totalOrderAmount.Add(decimal.NewFromFloat(v.OrderPaymentAmount))
		totalDiscountAmount = totalDiscountAmount.Add(decimal.NewFromFloat(v.TradeDiscount))
		mapOrderToTotalFeeAmount[v.OrderId] = decimal.NewFromFloat(v.OrderCommissionFee)
		mapOrderToTotalAmount[v.OrderId] = decimal.NewFromFloat(v.TradePaymentAmount)
		updateTrades = append(updateTrades, &do.ConsumeTrade{
			ConsumeTradeId:     v.ConsumeTradeId,
			OrderCommissionFee: v.OrderCommissionFee,
			TradePaymentAmount: v.TradePaymentAmount,
			TradeDiscount:      v.TradeDiscount,
			TradeAmount:        v.TradeAmount,
		})

		if val, ok := mapPayActivity[v.StoreId]; ok &&
			uint(val.PaymentTypeId) == in.DepositPaymentType &&
			val.CashDiscount > 0 && val.CashDiscount < 100 {
			paymentDiscountRules = append(paymentDiscountRules, &model.PaymentDiscountRuleVo{
				OrderId:      v.OrderId,
				DiscountType: "cash",
				Value:        val.CashDiscount,
			})
			paymentDiscount = val.CashDiscount
		}
		// 还款没有订单信息
		if v.TradeTypeId == consts.TRADE_TYPE_REPAYMENT {
			continue
		}

		updateOrders = append(updateOrders, &do.OrderData{
			OrderId:                 v.OrderId,
			OrderCommissionFee:      v.OrderCommissionFee,
			PayDiscountRatio:        paymentDiscount,
			PlatformCommissionRatio: commissionRatio,
			EpayCommissionRatio:     yopTradeRate,
		})
	}

	// 设置订单金额 单位为分且最小为1
	amountFloat, _ := tradePaymentAmount.Float64()
	orderAmountFloat, _ := totalOrderAmount.Float64()
	discountAmountFloat, _ := totalDiscountAmount.Float64()

	out := &model.PaymentOutput{
		Amount:         amountFloat,
		OrderAmount:    orderAmountFloat,
		DiscountAmount: discountAmountFloat,
		AccountBookNo:  accountBookNo,
		DiscountRules:  paymentDiscountRules,
	}

	if in.OnlyPrice {
		return out, nil
	}

	// 在线支付才检查是否有开通支付
	if in.DepositPaymentType == consts.PAYMENT_TYPE_ONLINE {
		type tmpStore struct {
			MerchantNo string
			StoreName  string
		}
		var storeInfo []*tmpStore
		err = dao.StoreBase.DB().Model(dao.StoreBase.Table(), "s").
			LeftJoin(dao.YeepayMerchant.Table(), "m", "m.store_id = s.store_id").
			Ctx(ctx).Fields(fmt.Sprintf("m.%s", dao.YeepayMerchant.Columns().MerchantNo), dao.StoreBase.Columns().StoreName).
			WhereIn(fmt.Sprintf("s.%s", dao.StoreBase.Columns().StoreId), storeIds).Scan(&storeInfo)
		if err != nil {
			return nil, err
		}
		for _, store := range storeInfo {
			if store.MerchantNo == "" {
				return nil, gerror.New(fmt.Sprintf("供应商 %s 暂未开通在线支付功能", store.StoreName))
			}
		}
	}

	titleRune := []rune(strings.Join(titles, ","))
	if len(titleRune) > 30 {
		titleRune = titleRune[:30]
	}
	out.Title = string(titleRune)

	if tradePaymentAmount.Cmp(decimal.Zero) <= 0 {
		return nil, errors.New("无需支付！")
	}

	if len(updateTrades) > 0 {
		err = dao.ConsumeTrade.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
			return s.UpdateOrderDataAmount(ctx, &orderDataAmount{
				updateTrades:             updateTrades,
				updateOrders:             updateOrders,
				mapOrderToTotalAmount:    mapOrderToTotalAmount,
				mapOrderToTotalFeeAmount: mapOrderToTotalFeeAmount,
			})
		})
		if err != nil {
			g.Log().Error(ctx, "updateTrade update", err)
			return nil, gerror.New("计算优惠失败，请稍后再试")
		}
	}
	sort.Slice(in.OrderId, func(i, j int) bool {
		return in.OrderId[i] < in.OrderId[j]
	})
	cache := gcache.NewAdapterRedis(g.Redis())
	unique, _ := gmd5.Encrypt(gstr.JoinAny(in.OrderId, ","))
	cacheKey := fmt.Sprintf("pay:order:TradeNo:%d:%s", in.PaymentChannelId, unique)
	val, err := cache.GetOrSetFuncLock(ctx, cacheKey, func(ctx context.Context) (value any, err error) {
		return s.GetTradeNo(ctx, in.OrderId)
	}, service.ConfigBase().GetOrderAutoCancelTime(ctx))
	if err != nil {
		return nil, err
	}
	// 生成联合支付订单id
	out.TradeNo = val.String()
	return out, nil
}

type orderDataAmount struct {
	updateTrades             []*do.ConsumeTrade
	updateOrders             []*do.OrderData
	mapOrderToTotalAmount    map[string]decimal.Decimal
	mapOrderToTotalFeeAmount map[string]decimal.Decimal
}

// UpdateOrderDataAmount 更新费用
func (s *sConsumeDeposit) UpdateOrderDataAmount(ctx context.Context, in *orderDataAmount) error {
	_, tradeErr := dao.ConsumeTrade.Ctx(ctx).OnConflict(dao.ConsumeTrade.Columns().ConsumeTradeId).Save(in.updateTrades)
	if tradeErr != nil {
		return tradeErr
	}
	if len(in.updateOrders) == 0 {
		return nil
	}
	_, orderErr := dao.OrderData.Ctx(ctx).OnConflict(dao.OrderData.Columns().OrderId).Save(in.updateOrders)
	if orderErr != nil {
		return orderErr
	}
	for _, order := range in.updateOrders {
		commissionFee := decimal.Zero
		orderItemsTotal := decimal.Zero
		orderItems := make([]*entity.OrderItem, 0)
		itemErr := dao.OrderItem.Ctx(ctx).
			Fields(dao.OrderItem.Columns().OrderItemId, dao.OrderItem.Columns().StoreId, dao.OrderItem.Columns().OrderItemAmount).
			Where(dao.OrderItem.Columns().OrderId, order.OrderId).
			Scan(&orderItems)
		if itemErr != nil {
			return itemErr
		}
		for _, item := range orderItems {
			orderItemAmount := pricing.CalculateDiscount(decimal.NewFromFloat(item.OrderItemAmount), decimal.NewFromFloat(order.PayDiscountRatio.(float64)))
			fee := pricing.CalculateCommissionFee(orderItemAmount, decimal.NewFromFloat(order.PlatformCommissionRatio.(float64)))
			item.OrderItemCommissionRate = order.PlatformCommissionRatio.(float64)
			item.OrderItemPaymentAmount, _ = orderItemAmount.Float64()
			item.OrderItemDiscountAmount, _ = orderItemAmount.Sub(decimal.NewFromFloat(item.OrderItemAmount)).Float64()
			item.OrderItemCommissionFee, _ = fee.Float64()
			commissionFee = commissionFee.Add(fee)
			orderItemsTotal = orderItemsTotal.Add(orderItemAmount)
		}
		deviation := commissionFee.Sub(in.mapOrderToTotalFeeAmount[order.OrderId.(string)])
		deviationPayAmount := orderItemsTotal.Sub(in.mapOrderToTotalAmount[order.OrderId.(string)])
		doOrderItems := make([]*do.OrderItem, 0, len(orderItems))
		for _, item := range orderItems {
			// 进行分摊误差，每次分摊 0.01
			if deviation.GreaterThan(decimal.Zero) &&
				decimal.NewFromFloat(item.OrderItemCommissionFee).GreaterThanOrEqual(decimal.Zero) {
				penny := decimal.NewFromFloat(0.01)
				item.OrderItemCommissionFee, _ = decimal.NewFromFloat(item.OrderItemCommissionFee).Sub(penny).Float64()
				deviation = deviation.Sub(penny)
			}
			if deviationPayAmount.GreaterThan(decimal.Zero) &&
				decimal.NewFromFloat(item.OrderItemPaymentAmount).GreaterThan(decimal.NewFromFloat(0.02)) {
				penny := decimal.NewFromFloat(0.01)
				item.OrderItemPaymentAmount, _ = decimal.NewFromFloat(item.OrderItemPaymentAmount).Sub(penny).Float64()
				deviationPayAmount = deviationPayAmount.Sub(penny)
			}
			doOrderItems = append(doOrderItems, &do.OrderItem{
				OrderItemId:             item.OrderItemId,
				OrderItemPaymentAmount:  item.OrderItemPaymentAmount,
				OrderItemDiscountAmount: item.OrderItemDiscountAmount,
				OrderItemCommissionRate: item.OrderItemCommissionRate,
				OrderItemCommissionFee:  item.OrderItemCommissionFee,
			})
		}

		if deviation.GreaterThan(decimal.Zero) {
			g.Log().Error(ctx, "订单佣金计算错误", g.Map{"calcFree": commissionFee})
			return gerror.NewCode(code.OrderCreateFail, "创建订单支付信息失败！")
		}
		if deviationPayAmount.GreaterThan(decimal.Zero) {
			g.Log().Error(ctx, "订单部分金额计算错误", g.Map{"calcFree": commissionFee})
			return gerror.NewCode(code.OrderCreateFail, "创建订单支付信息失败！")
		}
		_, orderItemErr := dao.OrderItem.Ctx(ctx).OnConflict(dao.OrderItem.Columns().OrderItemId).Save(doOrderItems)
		if orderItemErr != nil {
			return orderItemErr
		}
	}
	return nil
}

func (s *sConsumeDeposit) checkTrade(ctx context.Context, input *model.PaymentInput) ([]*entity.ConsumeTrade, error) {
	consumeTrades, err := dao.ConsumeTrade.Find(ctx, nil, do.ConsumeTrade{
		OrderId:      input.OrderId,
		BuyerStoreId: input.BuyerStoreId,
	})
	if err != nil {
		return nil, err
	}
	if len(consumeTrades) == 0 {
		return nil, errors.New("交易订单不存在")
	}

	// 判断是否可以联合支付

	// 是否包含已付款
	for _, trade := range consumeTrades {
		if trade.TradeIsPaid == consts.ORDER_PAID_STATE_YES {
			return nil, errors.New(fmt.Sprintf("%s 订单状态不为待付款状态！", trade.OrderId))
		}
	}

	return consumeTrades, nil
}
