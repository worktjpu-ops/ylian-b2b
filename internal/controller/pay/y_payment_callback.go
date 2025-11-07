package pay

import (
	"context"
	"net/http"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/mileusna/useragent"
	"github.com/shopspring/decimal"
	"yinglianai.com/api/pay"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/dao/global"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/service"
	"yinglianai.com/utility/yeepay"
	"yinglianai.com/utility/yeepay/auth/verifiers"
	yopconsts "yinglianai.com/utility/yeepay/consts"
	"yinglianai.com/utility/yeepay/notify"
)

var (
	BuyerPaymentCallback = cPaymentCallback{}
)

type cPaymentCallback struct{}

func (c *cPaymentCallback) decryptionRequest(ctx context.Context, p pay.PaymentYopPayload, data any) ([]byte, error) {
	appKey := g.Cfg("pay").MustGet(ctx, "yop.appKey").String()
	if appKey != p.CustomerIdentification {
		return nil, gerror.New("参数错误，请稍后再试")
	}
	client, err := service.PaymentYop().GetClient(ctx)
	if err != nil {
		glog.Error(ctx, "get PaymentYop error", err)
		return nil, gerror.New("请求异常，请稍后再试")
	}

	h, _ := notify.NewRSANotifyHandler(client.PrivateKey(), verifiers.NewYopPayPubKeyVerifier())
	r := ghttp.RequestFromCtx(ctx)
	content, err := h.ParseNotifyRequest(ctx, r.Request, data)
	if err != nil {
		glog.Error(ctx, "ParseNotifyRequest error", err)
		return nil, gerror.New("请求异常，请稍后再试")
	}
	return content, nil
}

// YopNotify 易宝聚支付回调
func (c *cPaymentCallback) YopNotify(ctx context.Context, req *pay.PaymentYopNotifyReq) (res *pay.PaymentYopNotifyRes, err error) {
	data := &yeepay.TransactionResultNotify{}
	r := ghttp.RequestFromCtx(ctx)

	content, err := c.decryptionRequest(ctx, req.PaymentYopPayload, data)
	if err != nil {
		return nil, gerror.New("请求异常，请稍后再试")
	}
	// 处理订单
	orderId, err := service.ConsumeDeposit().GetOrderId(ctx, data.OrderId)
	if err != nil {
		glog.Error(ctx, "no found order", err)
		return
	}

	payAmountDeimal, err := decimal.NewFromString(data.PayAmount)
	if err != nil {
		return nil, err
	}
	orderAmountDeimal, err := decimal.NewFromString(data.OrderAmount)
	if err != nil {
		return nil, err
	}
	depositTotalFee, _ := payAmountDeimal.Float64()
	depositPrice, _ := orderAmountDeimal.Float64()
	deposit := &model.ConsumeDepositInput{
		DepositNo:            data.OrderId, // 支付号
		DepositTradeNo:       data.ChannelOrderId,
		DepositOtherTradeNo:  data.UniqueOrderNo,
		OrderId:              orderId, // 多个订单
		PaymentChannelId:     c.yopChannelToId(ctx, data),
		DepositSubject:       data.MerchantName,
		DepositPaymentType:   consts.PAYMENT_TYPE_ONLINE,
		DepositTradeStatus:   data.Status,
		DepositBuyerId:       data.PayerInfo.UserID,
		DepositTotalFee:      depositTotalFee,
		DepositPrice:         depositPrice,
		DepositNotifyTime:    gtime.Now(),
		DepositNotifyType:    "yop", // 易宝通知
		DepositTime:          gtime.NewFromStr(data.PaySuccessDate).UnixMilli(),
		DepositService:       data.PayWay,
		DepositNotifyContext: string(content),
	}
	if deposit.PaymentChannelId == consts.PAYMENT_CHANNEL_WECHAT {
		deposit.IsWechatB2BPay = data.BasicsProductThird == "B2B" // 微信企业付款
	}

	_, err = service.ConsumeDeposit().ProcessDeposit(ctx, deposit)

	if err != nil {
		return res, err
	}

	_, _ = r.Response.WriteString("SUCCESS")
	return
}

// YopRegisterNotify 易宝注册入网通知
func (c *cPaymentCallback) YopRegisterNotify(ctx context.Context, req *pay.PaymentYopRegisterNotifyReq,
) (res *pay.PaymentYopRegisterNotifyRes, err error) {
	data := &yeepay.RegisterResultNotify{}
	r := ghttp.RequestFromCtx(ctx)
	content, err := c.decryptionRequest(ctx, req.PaymentYopPayload, data)
	if err != nil {
		return nil, gerror.New("请求异常，请稍后再试")
	}
	err = service.PaymentYop().RegisterNotify(ctx, &model.YopRegisterNotifyInput{
		RegisterResultNotify: data,
		Content:              content,
	})
	if err != nil {
		return nil, err
	}
	_, _ = r.Response.WriteString("SUCCESS")
	return
}

// YopSettlementNotify 易宝清算通知
func (c *cPaymentCallback) YopSettlementNotify(ctx context.Context, req *pay.PaymentYopClearingNotifyReq,
) (res *pay.PaymentYopClearingNotifyRes, err error) {
	data := &yeepay.ClearingResultNotify{}
	r := ghttp.RequestFromCtx(ctx)
	content, err := c.decryptionRequest(ctx, req.PaymentYopPayload, data)
	if err != nil {
		return nil, gerror.New("请求异常，请稍后再试")
	}
	g.Log().Info(ctx, "YopSettlementNotify", string(content))
	_, _ = r.Response.WriteString("SUCCESS")
	return
}

// YopRefundResultNotify 易宝退款通知
func (c *cPaymentCallback) YopRefundResultNotify(ctx context.Context, req *pay.PaymentYopRefundNotifyReq,
) (res *pay.PaymentYopRefundNotifyRes, err error) {
	data := &yeepay.RefundResultNotify{}
	r := ghttp.RequestFromCtx(ctx)
	_, err = c.decryptionRequest(ctx, req.PaymentYopPayload, data)
	if err != nil {
		return nil, gerror.New("请求异常，请稍后再试")
	}

	if err := service.SellerOrderReturn().DealOrderReturnRefundNotify(ctx, data); err != nil {
		g.Log().Errorf(ctx, "YopRefundResultNotify faile: %s", err)
	} else {
		_, _ = r.Response.WriteString("SUCCESS")
	}

	return
}

// YopBalanceRefundResultNotify 易宝退款通知
func (c *cPaymentCallback) YopBalanceRefundResultNotify(ctx context.Context, req *pay.PaymentYopBalanceRefundNotifyReq,
) (res *pay.PaymentYopBalanceRefundNotifyRes, err error) {
	data := &yeepay.RefundResultNotify{}
	r := ghttp.RequestFromCtx(ctx)
	content, err := c.decryptionRequest(ctx, req.PaymentYopPayload, data)
	if err != nil {
		return nil, gerror.New("请求异常，请稍后再试")
	}

	in := &model.WalletWithdrawRefundNotifyInput{
		NotifyContent: content,
		RefundResult:  data,
	}
	if err = service.Wallet().WithdrawRefundNotify(ctx, in); err != nil {
		g.Log().Errorf(ctx, "YopBalanceRefundResultNotify faile: %s", err)
		return
	}
	_, _ = r.Response.WriteString("SUCCESS")
	return
}

// YopAccountPayOrderResultNotify 易宝付款通知
func (c *cPaymentCallback) YopAccountPayOrderResultNotify(ctx context.Context, req *pay.PaymentYopAccountPayOrderNotifyReq,
) (res *pay.PaymentYopAccountPayOrderNotifyRes, err error) {
	data := &yeepay.AccountPayOrderNotify{}
	r := ghttp.RequestFromCtx(ctx)
	content, err := c.decryptionRequest(ctx, req.PaymentYopPayload, data)
	if err != nil {
		return nil, gerror.New("请求异常，请稍后再试")
	}

	in := &model.ConsumeWithdrawResultNotifyInput{
		NotifyContent: content,
		Notify:        data,
	}
	if err = service.ConsumeWithdraw().ResultNotify(ctx, in); err != nil {
		g.Log().Errorf(ctx, "YopAccountPayOrderResultNotify faile: %s", err)
		return
	}
	_, _ = r.Response.WriteString("SUCCESS")
	return
}

// see https://open.yeepay.com/docs/products/fwssfk/spis/5f5b1e807382c1001b08dda6
func (c *cPaymentCallback) yopChannelToId(_ context.Context, data *yeepay.TransactionResultNotify) uint {
	switch data.PayWay {
	case yopconsts.PayChannelBankTransfer:
		return consts.PAYMENT_CHANNEL_BANK_TRANSFER
	case yopconsts.PayChannelMoney:
		return consts.PAYMENT_CHANNEL_MONEY
	}
	// 优先使用上面的支付方式，下面是 渠道类型 类型
	switch data.Channel {
	case yopconsts.PayChannelWechat:
		return consts.PAYMENT_CHANNEL_WECHAT
	case yopconsts.PayChannelAlipay:
		return consts.PAYMENT_CHANNEL_ALIPAY
	default:
		return 0
	}
}

func (c *cPaymentCallback) MiniProgramNotify(ctx context.Context, req *pay.WechatMiniProgramNotifyReq) (res *pay.WechatMiniProgramNotifyRes, err error) {
	r := g.RequestFromCtx(ctx)
	ctx = context.WithValue(ctx, consts.ContextWechatAppId, req.AppID)

	if r.Method == http.MethodGet {
		err = service.MiniProgram().VerifyURL(ctx)
		if err != nil {
			return nil, err
		}
		_, _ = r.Response.WriteString(req.EchoStr)
		return
	}
	err = service.MiniProgram().CallbackNotify(ctx, r.Request, r.Response.BufferWriter)
	return nil, err
}

func (c *cPaymentCallback) wxNotify(ctx context.Context, req *pay.PaymentWechatNotifyReq) (res *pay.PaymentWechatNotifyRes, err error) {

	return
}

// AlipayRerun 支付宝支付回调
func (c *cPaymentCallback) alipayRerun(ctx context.Context, req *pay.PaymentAlipayReturnReq) (res *pay.PaymentAlipayReturnRes, err error) {

	r := g.RequestFromCtx(ctx)
	outTradeNo := req.OutTradeNo

	//订单编号
	orderId, err := service.ConsumeDeposit().GetOrderId(ctx, outTradeNo)
	if err != nil {
		glog.Error(ctx, err)
		return
	}

	var redirectUrl string
	if useragent.Parse(g.RequestFromCtx(ctx).UserAgent()).Mobile {
		redirectUrl = global.BuyerDomain + "/member/order/detail?init_pay_flag=1&on=" + orderId
	} else {
		redirectUrl = global.BuyerDomain + "/user/order/detail?init_pay_flag=1&order_id=" + orderId
	}

	r.Response.ClearBuffer()
	r.Response.RedirectTo(redirectUrl)

	res = &pay.PaymentAlipayReturnRes{}
	return
}

// AlipayNotify 支付宝支付回调
func (c *cPaymentCallback) alipayNotify(ctx context.Context, req *pay.PaymentAlipayNotifyReq) (res *pay.PaymentAlipayNotifyRes, err error) {
	/*
		now := gtime.Now()

		// 解析异步通知的参数
		// req：*http.Request
		notifyReq, err := alipay.ParseNotifyToBodyMap(g.RequestFromCtx(ctx).Request)
		if err != nil {
			xlog.Error(err)
			return
		}

		// 支付宝异步通知验签（公钥证书模式）
		// 支付宝证书路径
		path := utility.UploadPath(ctx)
		alipayPublicCertPath := service.ConfigBase().GetStr(ctx, "alipay_cert_path", "")
		alipayPublicCertPath = path + alipayPublicCertPath
		alipayPublicCert, err := os.ReadFile(alipayPublicCertPath)
		if err != nil {
			xlog.Error(err)
			return
		}

		// 支付宝异步通知验签（公钥模式）
		//ok, err = alipay.VerifySign(aliPayPublicKey, notifyReq)

		// 支付宝异步通知验签（公钥证书模式）
		ok, err := alipay.VerifySignWithCert(alipayPublicCert, notifyReq)
		if err != nil {
			xlog.Error(err)
			return
		}

		if !ok {
			r := g.RequestFromCtx(ctx)
			r.Response.ClearBuffer()
			r.Response.WriteExit("failure")
		}

		// 如果需要，可将 BodyMap 内数据，Unmarshal 到指定结构体指针 ptr
		//err = notifyReq.Unmarshal(ptr)

		//验证通过
		//交易号
		outTradeNo := notifyReq.GetString("out_trade_no")

		//处理订单
		//订单编号
		orderId, err := service.ConsumeDeposit().GetOrderId(ctx, outTradeNo)
		if err != nil {
			xlog.Error(err)
			return
		}

		deposit := do.ConsumeDeposit{}
		deposit.DepositNo = outTradeNo
		deposit.DepositTradeNo = notifyReq.Get("trade_no")
		deposit.OrderId = orderId
		deposit.DepositSubject = notifyReq.Get("subject")
		deposit.DepositQuantity = notifyReq.Get("quantity")
		deposit.DepositNotifyTime = now
		deposit.DepositSellerId = notifyReq.Get("seller_id")
		deposit.DepositIsTotalFeeAdjust = notifyReq.Get("is_total_fee_adjust")

		deposit.DepositTotalFee = notifyReq.GetInterface("total_amount")
		deposit.DepositPrice = deposit.DepositTotalFee

		deposit.DepositBuyerId = notifyReq.Get("buyer_id")
		deposit.DepositTime = now.UnixMilli()
		deposit.DepositPaymentType = consts.PAYMENT_TYPE_ONLINE
		deposit.DepositService = notifyReq.Get("exterface")
		//deposit.DepositSign = result.Si
		//deposit.DepositExtraParam(JSONUtil.toJsonStr(consumeDeposit));
		deposit.PaymentChannelId = consts.PAYMENT_CHANNEL_WECHAT
		deposit.DepositTradeStatus = notifyReq.Get("trade_status")

		//deposit.DepositState = 1

		_, err = service.ConsumeDeposit().ProcessDeposit(ctx, &deposit)

		if err != nil {
			return res, err
		}

		// ====异步通知，返回支付宝平台的信息====
		// 文档：https://opendocs.alipay.com/open/203/105286
		// 程序执行完后必须打印输出“success”（不包含引号）。如果商户反馈给支付宝的字符不是success这7个字符，支付宝服务器会不断重发通知，直到超过24小时22分钟。一般情况下，25小时以内完成8次通知（通知的间隔频率一般是：4m,10m,10m,1h,2h,6h,15h）

		r := g.RequestFromCtx(ctx)
		r.Response.ClearBuffer()
		r.Response.WriteExit("success")
	*/
	return

}
