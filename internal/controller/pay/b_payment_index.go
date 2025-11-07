package pay

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/gogf/gf/v2/crypto/gmd5"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/gogf/gf/v2/text/gstr"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/shopspring/decimal"
	"yinglianai.com/api/pay"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/dao"
	"yinglianai.com/internal/dao/global"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/internal/service"
	yopconsts "yinglianai.com/utility/yeepay/consts"
)

var (
	PaymentIndex = cPaymentIndex{}
)

type cPaymentIndex struct{}

// MoneyPay 余额支付
func (c *cPaymentIndex) MoneyPay(ctx context.Context, req *pay.PaymentReq) (res *pay.PaymentRes, err error) {
	// 获取登录用户ID
	storeId := service.BizCtx().GetStoreId(ctx)

	// 初始化支付结果
	res = &pay.PaymentRes{
		OrderId: gstr.Join(req.OrderId, ","),
	}

	// 检查支付密码
	_, err = c.checkPayPasswd(ctx, storeId, req.Password)
	if err != nil {
		return nil, err
	}

	payInfo, err := service.ConsumeDeposit().GetPayResult(ctx, &model.PaymentInput{
		OrderId:            req.OrderId,
		PaymentChannelId:   consts.PAYMENT_CHANNEL_MONEY,
		DepositPaymentType: consts.PAYMENT_TYPE_ONLINE,
		BuyerStoreId:       storeId,
	})
	if err != nil {
		glog.Error(ctx, err)
		return
	}
	// 判断采购商余额是否足够
	storeResource, err := dao.StoreResource.GetBuyerResource(ctx, service.BizCtx().GetStoreId(ctx))
	if err != nil {
		return nil, gerror.New("余额不足！")
	}
	if storeResource.AccountBookNo == "" {
		return nil, gerror.New("余额不足！请先充值")
	}
	if decimal.NewFromFloat(payInfo.Amount).Cmp(decimal.NewFromFloat(storeResource.YopBalance)) > 0 {
		return nil, gerror.New("余额不足！请先充值!")
	}

	bm := g.Map{
		"ypAccountBookNo": storeResource.YopAccountBookNo,
		"orderInfo": g.Map{
			"orderAmount":     payInfo.Amount,
			"goodsName":       payInfo.Title,
			"fundProcessType": yopconsts.FundProcessTypeRealTime, // 分账订单标记 DELAY_SETTLE:需要分账 REAL_TIME:不需要分账
			"notifyUrl":       getCallbackDomain("/b/v1/pay/yop_notify/callback"),
			"csUrl":           getCallbackDomain("/b/v1/pay/yop_notify/callback/clearing"), // 清算回调地址
			"orderId":         payInfo.TradeNo,
			//"memo":            "", // 对账备注
		},
	}

	_, err = service.PaymentYop().AccountBookPayOrder(ctx, bm)
	if err != nil {
		glog.Error(ctx, "AggPayTutelage:", err)
		return
	}

	res.Paid = true
	return
}

/**
 * 验证支付密码
 *
 * @param userId
 * @param password
 * @return
 */
func (c *cPaymentIndex) checkPayPasswd(ctx context.Context, storeId uint, password string) (bool, error) {
	// 获取买家支付信息
	storePay, _ := service.StorePay().GetPayPasswd(ctx, storeId)

	// 如果用户支付信息不为空且支付密码不为空
	if storePay != nil && storePay.UserPayPasswd != "" {
		userPaySalt := storePay.UserPaySalt
		saltPassword := gmd5.MustEncryptString(userPaySalt + gmd5.MustEncryptString(password))

		// 如果密码不匹配，抛出异常
		if saltPassword != storePay.UserPayPasswd {
			return false, gerror.New("支付密码错误！")
		}
	} else {
		return false, gerror.New("未设置支付密码！请设置后再试")
	}

	return true, nil
}

// WechatAppletPay 微信小程序支付
func (c *cPaymentIndex) WechatAppletPay(ctx context.Context, req *pay.WechatAppletPayReq) (res *pay.WechatAppletPayRes, err error) {
	user := service.BizCtx().GetUser(ctx)
	if user.OpenId == "" {
		return nil, gerror.New("获取 openid 失败，请重新登录")
	}
	appKey := service.MiniProgram().MchAppKey(ctx)
	if appKey == "" {
		return nil, gerror.New("参数有误")
	}
	b, err := service.MiniProgram().CheckSession(ctx, user.OpenId, user.SessionKey)
	if err != nil {
		return nil, err
	}
	if !b {
		if req.WxCode == "" {
			return nil, gerror.New("获取 openid 失败，请重新登录后再试")
		}
		loginRes, err := service.MiniProgram().Login(ctx, req.WxCode)
		if err != nil {
			return nil, err
		}
		user.OpenId = loginRes.OpenID
		user.SessionKey = loginRes.SessionKey
	}

	if req.IsWechatPay {
		return wechatPay(ctx, &model.PaymentInput{
			OrderId:            req.OrderId,
			PaymentChannelId:   consts.PAYMENT_CHANNEL_WECHAT,
			DepositPaymentType: consts.PAYMENT_TYPE_ONLINE,
			BuyerStoreId:       service.BizCtx().GetStoreId(ctx),
		}, user.SessionKey)
	}

	ext := map[string]any{
		"payWay":  yopconsts.PayWayMiniProgram,
		"channel": yopconsts.PayChannelWechat,
		"appId":   service.MiniProgram().AppId(ctx),
		"userId":  user.OpenId,
		"channelSpecifiedInfo": g.Map{
			"miniProgramAppKey": appKey,
			"sessionKey":        user.SessionKey,
		},
		"AggPayPrePay": true,
	}
	yopRes, err := yopPay(ctx, &model.PaymentInput{
		OrderId:            req.OrderId,
		PaymentChannelId:   consts.PAYMENT_CHANNEL_WECHAT,
		DepositPaymentType: consts.PAYMENT_TYPE_ONLINE,
		BuyerStoreId:       service.BizCtx().GetStoreId(ctx),
	}, ext)

	if err != nil {
		return nil, err
	}
	r := &g.MapStrStr{}
	err = json.Unmarshal([]byte(yopRes.PrePayTn), &r)
	if err != nil {
		return nil, err
	}
	err = gconv.Scan(r, &res)
	if err != nil {
		return nil, err
	}
	res.Mode = "retail_pay_goods"
	return res, nil
}

// WechatAppletSoloPay 微信小程序独立支付
func (c *cPaymentIndex) WechatAppletSoloPay(ctx context.Context, req *pay.WechatAppletSoloPayReq) (res *pay.WechatAppletSoloPayRes, err error) {
	appKey := service.MiniProgram().MchAppKey(ctx)
	if appKey == "" {
		return nil, gerror.New("参数有误")
	}
	if req.WxCode == "" {
		return nil, gerror.New("获取 openid 失败，请重新登录后再试")
	}
	loginRes, err := service.MiniProgram().Login(ctx, req.WxCode)
	if err != nil {
		g.Log().Warningf(ctx, "WechatAppletSoloPay err %s", err)
		return nil, gerror.New("获取用户信息失败")
	}
	openId := loginRes.OpenID
	sessionKey := loginRes.SessionKey
	ctx = context.WithValue(context.WithValue(ctx, consts.ContextWechatOpenId, loginRes.OpenID), consts.ContextWechatSessionKey, loginRes.SessionKey)

	if req.IsWechatPay {
		return wechatPay(ctx, &model.PaymentInput{
			OrderId:            req.OrderId,
			PaymentChannelId:   consts.PAYMENT_CHANNEL_WECHAT,
			DepositPaymentType: consts.PAYMENT_TYPE_ONLINE,
			BuyerStoreId:       nil,
		}, sessionKey)
	}

	ext := map[string]any{
		"payWay":  yopconsts.PayWayMiniProgram,
		"channel": yopconsts.PayChannelWechat,
		"appId":   service.MiniProgram().AppId(ctx),
		"userId":  openId,
		"channelSpecifiedInfo": g.Map{
			"miniProgramAppKey": appKey,
			"sessionKey":        sessionKey,
		},
		"AggPayPrePay": true,
	}
	yopRes, err := yopPay(ctx, &model.PaymentInput{
		OrderId:            req.OrderId,
		PaymentChannelId:   consts.PAYMENT_CHANNEL_WECHAT,
		DepositPaymentType: consts.PAYMENT_TYPE_ONLINE,
		BuyerStoreId:       nil,
	}, ext)

	if err != nil {
		return nil, err
	}
	r := &g.MapStrStr{}
	err = json.Unmarshal([]byte(yopRes.PrePayTn), &r)
	if err != nil {
		return nil, err
	}
	err = gconv.Scan(r, &res)
	if err != nil {
		return nil, err
	}
	res.Mode = "retail_pay_goods"
	return res, nil
}

// WechatAppletPay 微信App支付
func (c *cPaymentIndex) wechatAppPay(ctx context.Context, req *pay.WechatAppPayReq) (res *pay.WechatAppPayRes, err error) {
	return
}

// WechatJSAPIPay 微信JSAPI支付
func (c *cPaymentIndex) wechatJSAPIPay(ctx context.Context, req *pay.WechatJSAPIPayReq) (res *pay.WechatJSAPIPayRes, err error) {
	return
}

// WechatH5Pay 微信H5支付
func (c *cPaymentIndex) WechatH5Pay(ctx context.Context, req *pay.WechatH5PayReq) (res *pay.WechatH5PayRes, err error) {
	link, err := service.MiniProgram().GenerateURLScheme(ctx, &model.WechatGenerateURLSchemeInput{
		Path:       "pages-sub/pages/jumps/pay",
		Query:      "order_id=" + strings.Join(req.OrderId, ","),
		EnvVersion: req.WechatEnv,
	})
	if err != nil {
		return nil, err
	}
	return &pay.WechatH5PayRes{
		MwebUrl: link,
	}, nil
}

// AlipayH5Pay 支付宝H5支付
func (c *cPaymentIndex) AlipayH5Pay(ctx context.Context, req *pay.AlipayH5PayReq) (res *pay.AlipayH5PayRes, err error) {
	ext := map[string]any{
		"payWay":  yopconsts.PayWayH5Pay,
		"channel": yopconsts.PayChannelAlipay,
	}
	webUrl, err := yopPay(ctx, &model.PaymentInput{
		OrderId:            req.OrderId,
		PaymentChannelId:   consts.PAYMENT_CHANNEL_ALIPAY,
		DepositPaymentType: consts.PAYMENT_TYPE_ONLINE,
		BuyerStoreId:       service.BizCtx().GetStoreId(ctx),
	}, ext)
	if err != nil {
		return nil, err
	}
	return &pay.AlipayH5PayRes{
		MwebUrl: parseUrl(webUrl.PrePayTn),
	}, nil
}

// CreditPay 赊账支付
func (c *cPaymentIndex) CreditPay(ctx context.Context, req *pay.CreditPayReq) (res *pay.CreditPayRes, err error) {
	storeId := service.BizCtx().GetStoreId(ctx)

	// 处理订单支付结果
	payInfo := &model.PayMetVo{
		PaymentMetId:     consts.PAYMENT_MET_CREDIT,
		PaymentChannelId: consts.PAYMENT_CHANNEL_CREDIT,
		PaymentTypeId:    consts.PAYMENT_TYPE_CREDIT,
	}

	// 初始化支付结果
	res = &pay.CreditPayRes{
		OrderId: gstr.Join(req.OrderId, ","),
		Paid:    false,
	}

	// 处理支付
	processPayOutput, err := service.ConsumeTrade().CreditPay(ctx, gstr.Join(req.OrderId, ","), *payInfo)
	if err != nil {
		glog.Warningf(ctx, "pay failed, storeId %v err: %v", storeId, err)
		return nil, err
	}
	res.Paid = processPayOutput.Paid

	return
}

// DeliveryPay 货到付款支付
func (c *cPaymentIndex) DeliveryPay(ctx context.Context, req *pay.DeliveryPayReq) (res *pay.DeliveryPayRes, err error) {
	storeId := service.BizCtx().GetStoreId(ctx)

	// 处理订单支付结果
	payInfo := &model.PayMetVo{
		PaymentMetId:     consts.PAYMENT_MET_OFFLINE,
		PaymentChannelId: consts.PAYMENT_CHANNEL_DELIVER,
		PaymentTypeId:    consts.PAYMENT_TYPE_DELIVER,
	}

	// 初始化支付结果
	res = &pay.DeliveryPayRes{
		OrderId: gstr.Join(req.OrderId, ","),
		Paid:    false,
	}

	// 处理支付
	processPayOutput, err := service.ConsumeTrade().DeliveryPay(ctx, gstr.Join(req.OrderId, ","), *payInfo)
	if err != nil {
		glog.Warningf(ctx, "pay failed, storeId %v err: %v", storeId, err)
		return nil, err
	}
	res.Paid = processPayOutput.Paid

	return
}

// OfflinePay 线下支付
func (c *cPaymentIndex) OfflinePay(ctx context.Context, req *pay.OffLinePayReq) (res *pay.OffLinePayRes, err error) {
	storeId := service.BizCtx().GetStoreId(ctx)

	// 处理订单支付结果
	payInfo := &model.PayMetVo{
		PaymentMetId:     consts.PAYMENT_MET_OFFLINE,
		PaymentChannelId: consts.PAYMENT_CHANNEL_OFFLINE,
		PaymentTypeId:    consts.PAYMENT_TYPE_OFFLINE,
	}

	// 初始化支付结果
	res = &pay.OffLinePayRes{
		OrderId: gstr.Join(req.OrderId, ","),
		Paid:    false,
	}

	// 处理支付
	processPayOutput, err := service.ConsumeTrade().OffLinePay(ctx, gstr.Join(req.OrderId, ","), *payInfo)
	if err != nil {
		glog.Warningf(ctx, "pay failed, storeId %v err: %v", storeId, err)
		return nil, err
	}
	res.Paid = processPayOutput.Paid

	return
}

// BankTransferPay 银行转账支付
func (c *cPaymentIndex) BankTransferPay(ctx context.Context, req *pay.BankTransferPayReq) (res *pay.BankTransferPayRes, err error) {
	payInfo, err := service.ConsumeDeposit().GetPayResult(ctx, &model.PaymentInput{
		OrderId:            req.OrderId,
		PaymentChannelId:   consts.PAYMENT_CHANNEL_BANK_TRANSFER,
		DepositPaymentType: consts.PAYMENT_TYPE_ONLINE,
		BuyerStoreId:       service.BizCtx().GetStoreId(ctx),
	})
	if err != nil {
		glog.Error(ctx, err)
		return
	}

	bm := g.Map{
		"orderAmount":     payInfo.Amount,
		"goodsName":       payInfo.Title,
		"fundProcessType": yopconsts.FundProcessTypeRealTime, // 分账订单标记 DELAY_SETTLE:需要分账 REAL_TIME:不需要分账
		"notifyUrl":       getCallbackDomain("/b/v1/pay/yop_notify/callback"),
		"csUrl":           getCallbackDomain("/b/v1/pay/yop_notify/callback/clearing"), // 清算回调地址
		"orderId":         payInfo.TradeNo,
		//"memo":            "", // 对账备注
	}
	transferPay, err := service.PaymentYop().BankTransferPay(ctx, bm)
	if err != nil {
		glog.Error(ctx, "BankTransferPay:", err)
		return
	}
	res = (*pay.BankTransferPayRes)(transferPay)
	return
}

// CreateAccountsPayablePay 创建
func (c *cPaymentIndex) CreateAccountsPayablePay(ctx context.Context, req *pay.AccountsPayableReq) (res *pay.AccountsPayableRes, err error) {
	user := service.BizCtx().GetUser(ctx)

	if len(req.OrderId) > 30 {
		return nil, gerror.New("暂不支持 30 单以上一起还款")
	}

	// 生成订单编号
	orderId := service.NumberSeq().GenSeqNo(ctx, consts.SeqTypeDRepayment)
	tErr := dao.ConsumeRecord.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		subQuery := dao.OrderInfo.Ctx(ctx).
			Fields(dao.OrderInfo.Columns().OrderId).
			Where(dao.OrderInfo.Columns().OrderId, req.OrderId).
			Where(dao.OrderInfo.Columns().BuyerStoreId, user.StoreId).
			Where(dao.OrderInfo.Columns().PaymentTypeId, consts.PAYMENT_TYPE_CREDIT).
			Where(dao.OrderInfo.Columns().OrderIsSettlemented, false).
			Where(dao.OrderInfo.Columns().OrderLockStatus, false).
			Where(dao.OrderInfo.Columns().CreditRepayStatus, consts.ORDER_CREDIT_REPAY_STATUS_NEED)

		var orderDataList []*entity.OrderData
		err = dao.OrderData.Ctx(ctx).WhereIn(dao.OrderData.Columns().OrderId, subQuery).
			WhereGT(dao.OrderData.Columns().RepayAmount, 0).Scan(&orderDataList)

		if err != nil {
			return err
		}

		if len(orderDataList) != len(req.OrderId) {
			return gerror.New("订单中不允许包含已付款、正在售后或非赊账订单")
		}

		amount := decimal.NewFromFloat(0)
		for _, orderData := range orderDataList {
			amount = amount.Add(decimal.NewFromFloat(orderData.RepayAmount))
		}
		paymentAmount, _ := amount.Float64()
		_, err = dao.ConsumeRepayment.Ctx(ctx).Insert(&do.ConsumeRepayment{
			CtrId:    orderId,
			OrderIds: strings.Join(req.OrderId, ","),
		})
		if err != nil {
			return err
		}

		consumeTradeRow := &do.ConsumeTrade{
			OrderId:                  orderId,
			BuyerId:                  user.UserId,
			BuyerStoreId:             user.StoreId,
			SellerId:                 0,
			StoreId:                  0,
			SubsiteId:                0,
			TradeIsPaid:              consts.ORDER_PAID_STATE_NO,
			TradeTypeId:              consts.TRADE_TYPE_REPAYMENT,
			PaymentChannelId:         0,
			TradeModeId:              1,
			OrderPaymentAmount:       paymentAmount,
			OrderCommissionFee:       0,
			TradePaymentAmount:       paymentAmount,
			TradePaymentMoney:        0,
			TradePaymentRechargeCard: 0,
			TradePaymentPoints:       0,
			TradePaymentCredit:       0,
			TradePaymentRedpack:      0,
			TradeDiscount:            0,
			TradeAmount:              paymentAmount,
			TradeTitle:               "还款订单",
			TradeCreateTime:          time.Now().UnixMilli(),
		}

		if _, errConsumeTrade := service.ConsumeTrade().Add(ctx, consumeTradeRow); errConsumeTrade != nil {
			g.Log().Error(ctx, errConsumeTrade)
			return gerror.New("创建还款订单支付信息失败")
		}
		return nil
	})

	if tErr != nil {
		return nil, tErr
	}

	return &pay.AccountsPayableRes{OrderId: orderId}, nil
}

// GetPrice 获取订单价格
func (c *cPaymentIndex) GetPrice(ctx context.Context, req *pay.BuyerGetPriceReq) (res *pay.BuyerGetPriceRes, err error) {
	payInfo, err := service.ConsumeDeposit().GetPayResult(ctx, &model.PaymentInput{
		OrderId:            req.OrderId,
		PaymentChannelId:   req.PaymentChannelId,
		DepositPaymentType: req.DepositPaymentType,
		OnlyPrice:          true,
		BuyerStoreId:       service.BizCtx().GetStoreId(ctx),
	})
	if err != nil {
		glog.Error(ctx, err)
		return
	}

	return &pay.BuyerGetPriceRes{
		OrderAmount:    payInfo.OrderAmount,
		Amount:         payInfo.Amount,
		DiscountAmount: payInfo.DiscountAmount,
		DiscountRules:  payInfo.DiscountRules,
	}, nil
}

// GetPayResult 获取订单价格
func (c *cPaymentIndex) GetPayResult(ctx context.Context, req *pay.GetPayResultReq) (res *pay.GetPayResultRes, err error) {
	// 无论是单个或者多个订单合并支付，只要一个成功就可以了
	tradeCount, err := dao.ConsumeTrade.Ctx(ctx).WhereIn(dao.ConsumeTrade.Columns().OrderId, req.OrderId).
		Where(dao.ConsumeTrade.Columns().BuyerStoreId, service.BizCtx().GetStoreId(ctx)).
		Where(dao.ConsumeTrade.Columns().TradeIsPaid, consts.ORDER_PAID_STATE_YES).
		Count()
	if err != nil {
		return nil, err
	}
	if tradeCount > 0 {
		return &pay.GetPayResultRes{Paid: true}, err
	}
	// 有些不是标准订单，如充值，还款
	// 赊账在还款钱 ConsumeTrade 是未支付的，所以要多查一查订单
	count, err := dao.OrderInfo.Ctx(ctx).WhereIn(dao.OrderInfo.Columns().OrderId, req.OrderId).
		Where(dao.OrderInfo.Columns().BuyerStoreId, service.BizCtx().GetStoreId(ctx)).
		Where(dao.OrderInfo.Columns().OrderIsPaid, consts.ORDER_PAID_STATE_YES).
		Count()
	if err != nil {
		return nil, err
	}

	return &pay.GetPayResultRes{Paid: count > 0}, err
}

// yopPay 易宝H5聚支付
func yopPay(ctx context.Context, req *model.PaymentInput, ext map[string]any) (res *model.AggPayTutelageOutput, err error) {
	r := ghttp.RequestFromCtx(ctx)

	payInfo, err := service.ConsumeDeposit().GetPayResult(ctx, req)
	if err != nil {
		glog.Error(ctx, err)
		return
	}

	bm := g.Map{
		"orderAmount":     payInfo.Amount,
		"goodsName":       payInfo.Title,
		"fundProcessType": yopconsts.FundProcessTypeRealTime, // 分账订单标记 DELAY_SETTLE:需要分账 REAL_TIME:不需要分账
		"notifyUrl":       getCallbackDomain("/b/v1/pay/yop_notify/callback"),
		"redirectUrl":     getCallbackDomain("/"),                                      // 微信H5支付方式页面回跳地址
		"csUrl":           getCallbackDomain("/b/v1/pay/yop_notify/callback/clearing"), // 清算回调地址
		"scene":           yopconsts.PaySceneOffline,
		"userIp":          r.GetClientIp(),
		"orderId":         payInfo.TradeNo,
		//"memo":            "", // 对账备注
	}
	// 是充值订单,指定充值钱包
	if payInfo.AccountBookNo != "" {
		bm["ypAccountBookNo"] = payInfo.AccountBookNo
		bm["fundProcessType"] = yopconsts.FundProcessTypeRealTime
	}

	if ext["payWay"] == yopconsts.PayWayMiniProgram {
		bm["fundProcessType"] = yopconsts.FundProcessTypeRealTime
		bm["scene"] = "STORE_ASST"
	}

	for k, v := range ext {
		bm[k] = v
	}

	return service.PaymentYop().AggPayTutelage(ctx, bm)
}

func wechatPay(ctx context.Context, req *model.PaymentInput, sessionKey string) (res *pay.WechatAppletPayRes, err error) {
	payInfo, err := service.ConsumeDeposit().GetPayResult(ctx, req)
	if err != nil {
		glog.Error(ctx, err)
		return
	}
	tutelage, err := service.MiniProgram().AggPayTutelage(ctx, &model.WechatB2bPayInput{
		TradeNo:        payInfo.TradeNo,
		Title:          payInfo.Title,
		OrderAmount:    payInfo.OrderAmount,
		Amount:         payInfo.Amount,
		DiscountAmount: payInfo.DiscountAmount,
		SessionKey:     sessionKey,
	})
	if err != nil {
		return nil, err
	}
	return &pay.WechatAppletPayRes{
		SignData:  tutelage.SignData,
		Mode:      tutelage.Mode,
		Signature: tutelage.Signature,
		PaySig:    tutelage.PaySig,
	}, nil
}

func parseUrl(s string) string {
	parse, err := url.Parse(s)
	if err != nil || parse.Scheme != "https" {
		return s
	}
	return parse.Query().Get("url")
}

func getCallbackDomain(path string) string {
	return fmt.Sprintf("https://%s%s", global.BuyerDomain, path)
}
