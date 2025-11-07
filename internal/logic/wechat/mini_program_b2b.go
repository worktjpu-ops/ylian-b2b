package wechat

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/ArtisanCloud/PowerLibs/v3/object"
	"github.com/ArtisanCloud/PowerWeChat/v3/src/kernel"
	"github.com/ArtisanCloud/PowerWeChat/v3/src/miniProgram/b2b/request"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcache"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/shopspring/decimal"
	"yinglianai.com/internal/consts"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/service"
)

const (
	DeliveryTypeInCity  = 1 // 同城配送
	DeliveryTypeExpress = 2 // 快递配送
	DeliveryTypeStore   = 3 // 门店自提
	DeliveryTypeNone    = 4 // 无需配送与提货
)

type createB2bPayData struct {
	MchId             string                   `json:"mchid"`                   // 微信商户号
	OutTradeNo        string                   `json:"out_trade_no"`            // 商户订单号
	Description       string                   `json:"description"`             // 商品描述
	Amount            createB2bPayAmount       `json:"amount"`                  // 订单金额信息
	Attach            string                   `json:"attach,omitempty"`        // 附加数据（可选）
	ProductInfo       *createB2bPayProductInfo `json:"product_info,omitempty"`  // 商品信息（可选）
	DeliveryType      int                      `json:"delivery_type,omitempty"` // 配送方式（可选）
	NeedProfitSharing int                      `json:"need_profit_sharing"`     // 数字 0（或者不填）标识不需要分账，数字 1 标识需要分账
	Env               int                      `json:"env"`                     // 下单环境
}

// createB2bPayAmount 定义了订单金额的详细信息
type createB2bPayAmount struct {
	ProductAmount int64  `json:"product_amount,omitempty"` // 商品原总金额（可选）
	Freight       int64  `json:"freight,omitempty"`        // 运费（可选）
	Discount      int64  `json:"discount,omitempty"`       // 总优惠金额（可选）
	OtherFee      int64  `json:"other_fee,omitempty"`      // 其他费用（可选）
	OrderAmount   int64  `json:"order_amount"`             // 订单总金额
	Currency      string `json:"currency,omitempty"`       // 货币类型（可选）
}

// ProductInfo 定义了订单中商品的详细信息
type createB2bPayProductInfo struct {
	SpuID     string `json:"spu_id"`     // 商品编号
	SkuID     string `json:"sku_id"`     // 商品规格编号
	Title     string `json:"title"`      // 商品标题
	Path      string `json:"path"`       // 商详页小程序路径
	HeadImg   string `json:"head_img"`   // 商品主图
	Category  string `json:"category"`   // 类目
	SkuAttr   string `json:"sku_attr"`   // sku属性
	OrgPrice  int32  `json:"org_price"`  // 商品原价
	SalePrice int32  `json:"sale_price"` // 商品售价
	Quantity  int32  `json:"quantity"`   // 商品数量
}

func (s *sMiniProgram) amountToWxAmount(amount float64) int64 {
	return decimal.NewFromFloat(amount).Mul(decimal.NewFromInt(100)).IntPart()
}

func (s *sMiniProgram) wxAmountToAmount(amount int64) float64 {
	f, _ := decimal.NewFromInt(amount).Div(decimal.NewFromInt(100)).Float64()
	return f
}

func (s *sMiniProgram) AggPayTutelage(ctx context.Context, in *model.WechatB2bPayInput) (*model.WechatB2bPayOutput, error) {
	cache := gcache.NewAdapterRedis(g.Redis())
	orderAutoCancelTime := service.ConfigBase().GetOrderAutoCancelTime(ctx)
	cacheKey := fmt.Sprintf("pay:order:wxb2b:%s", in.TradeNo)
	val, cacheErr := cache.GetOrSetFuncLock(ctx, cacheKey, func(ctx context.Context) (value interface{}, err error) {
		payRes := s.aggPayTutelage(ctx, in)
		if err != nil {
			return nil, err
		}
		return gconv.String(payRes), nil
	}, orderAutoCancelTime)
	if cacheErr != nil {
		return nil, cacheErr
	}
	var out *model.WechatB2bPayOutput
	varErr := val.Struct(&out)
	return out, varErr
}

func (s *sMiniProgram) aggPayTutelage(ctx context.Context, in *model.WechatB2bPayInput) *model.WechatB2bPayOutput {
	var deliveryType = DeliveryTypeNone
	b2bAppKey := s.MchAppKey(ctx)
	if s.isSandbox(ctx) {
		b2bAppKey = s.sandboxAppKey(ctx)
		deliveryType = DeliveryTypeNone
	}

	signData := &createB2bPayData{
		MchId:       s.mcgId(ctx),
		OutTradeNo:  in.TradeNo,
		Description: in.Title,
		Amount: createB2bPayAmount{
			ProductAmount: s.amountToWxAmount(in.OrderAmount),
			Discount:      s.amountToWxAmount(in.DiscountAmount),
			OrderAmount:   s.amountToWxAmount(in.Amount),
			Currency:      "CNY",
		},
		Attach:            "",
		DeliveryType:      deliveryType,
		NeedProfitSharing: 0,
		Env:               s.env(ctx),
	}

	instance, err := s.instance(ctx)
	if err != nil {
		return nil
	}
	payment, err := instance.B2B.CreatePayment(in.SessionKey, signData, b2bAppKey)
	if err != nil {
		return nil
	}
	out := &model.WechatB2bPayOutput{}
	_ = gconv.Scan(payment, &out)
	return out
}

const (
	OrderInit             = "ORDER_INIT"              // 订单初始化
	OrderPrePay           = "ORDER_PRE_PAY"           // 订单预下单成功，待支付
	OrderPaySuccess       = "ORDER_PAY_SUCC"          // 订单支付成功
	OrderClose            = "ORDER_CLOSE"             // 订单已关闭
	OrderRefundProcessing = "ORDER_REFUND_PROCESSING" // 订单正在退款中
	OrderRefund           = "ORDER_REFUND"            // 订单已有退款
)

// handelB2bPayNotify 处理订单回调
func (s *sMiniProgram) handelB2bPayNotify(ctx context.Context, in *model.WechatB2bPayNotifyInput) (err error) {
	if in.PayStatus != OrderPaySuccess {
		return nil
	}

	orderId, err := service.ConsumeDeposit().GetOrderId(ctx, in.OutTradeNo)
	if err != nil {
		glog.Error(ctx, "no found order", err)
		return
	}

	cdIn := &model.ConsumeDepositInput{
		DepositNo:            in.OutTradeNo, // 支付号
		DepositTradeNo:       in.WxPayTransactionID,
		DepositOtherTradeNo:  in.OrderID,
		OrderId:              orderId, // 多个订单
		PaymentChannelId:     consts.PAYMENT_CHANNEL_WECHAT,
		DepositSubject:       "颖链商城购物",
		DepositPaymentType:   consts.PAYMENT_TYPE_ONLINE,
		DepositTradeStatus:   in.PayStatus,
		DepositBuyerId:       in.PayerOpenID,
		DepositTotalFee:      s.wxAmountToAmount(in.Amount.PayerAmount),
		DepositPrice:         s.wxAmountToAmount(in.Amount.OrderAmount),
		DepositNotifyTime:    gtime.Now(),
		DepositNotifyType:    "wechat",
		DepositTime:          gtime.NewFromStr(in.PayTime).UnixMilli(),
		DepositService:       "B2B",
		DepositNotifyContext: string(in.Content),
	}

	_, err = service.ConsumeDeposit().ProcessDeposit(ctx, cdIn)
	return
}

// GetOrder 查询订单
func (s *sMiniProgram) GetOrder(ctx context.Context, orderId string) (out *model.WechatB2bGetOrderOutput, err error) {
	instance, err := s.instance(ctx)
	if err != nil {
		return nil, err
	}

	res, err := instance.B2B.GetOrder(ctx, &request.GetOrderReq{MchID: s.mcgId(ctx), OutTradeNo: orderId})
	if err != nil {
		return nil, err
	}

	if res.ErrCode != "" && res.ErrCode != "0" {
		return nil, gerror.Newf("code %s, msg %s", res.ErrCode, res.ErrMsg)
	}

	out = &model.WechatB2bGetOrderOutput{
		AppID:              res.AppID,
		MchID:              res.MchID,
		OutTradeNo:         res.OrderID,
		OrderID:            orderId,
		PayStatus:          res.PayStatus,
		PayTime:            res.PayTime,
		Attach:             res.Attach,
		PayerOpenid:        res.PayerOpenid,
		OrderAmount:        s.wxAmountToAmount(res.Amount.OrderAmount),
		PayerAmount:        s.wxAmountToAmount(res.Amount.PayerAmount),
		WxPayTransactionID: res.WxPayTransactionID,
		Env:                res.Env,
	}
	return out, nil
}

const (
	RefundSourceManual int = 1 // 人工客服退款
	RefundSourceUser   int = 2 // 用户自己退款
	RefundSourceOther  int = 3 // 其他
)

// Refund 退款
func (s *sMiniProgram) Refund(ctx context.Context, in *model.WechatB2bRefundOrderInput) (out *model.WechatB2bRefundOrderOutput, err error) {
	instance, err := s.instance(ctx)
	if err != nil {
		return nil, err
	}
	refundRequestNo := service.NumberSeq().GenSeqNo(ctx, consts.SeqTypeRefund)

	res, err := instance.B2B.Refund(ctx, &request.RefundReq{
		MchID:        s.mcgId(ctx),
		OutTradeNo:   in.OrderId,
		OutRefundNo:  refundRequestNo,
		RefundAmount: s.amountToWxAmount(in.Amount),
		RefundFrom:   RefundSourceOther,
		//RefundReason: 0,
		AppKey: s.MchAppKey(ctx),
	})
	if err != nil {
		return nil, err
	}

	if res.ErrCode != "" && res.ErrCode != "0" {
		return nil, gerror.Newf("code %s, msg %s", res.ErrCode, res.ErrMsg)
	}

	out = &model.WechatB2bRefundOrderOutput{
		RefundID:    res.OutRefundNo,
		OutRefundNo: res.RefundID,
		OrderID:     res.OutTradeNo,
		OutTradeNo:  res.OrderID,
	}
	return out, nil
}

// QueryRefund 查询退款
func (s *sMiniProgram) QueryRefund(ctx context.Context, in *model.WechatB2bQueryRefundOrderInput) (out *model.WechatB2bQueryRefundOrderOutput, err error) {
	instance, err := s.instance(ctx)
	if err != nil {
		return nil, err
	}

	res, err := instance.B2B.GetRefund(ctx, &request.GetRefundReq{
		MchID:       s.mcgId(ctx),
		OutRefundNo: in.RefundOrderId,
	})
	if err != nil {
		return nil, err
	}

	if res.ErrCode != "" && res.ErrCode != "0" {
		return nil, gerror.Newf("code %s, msg %s", res.ErrCode, res.ErrMsg)
	}

	out = &model.WechatB2bQueryRefundOrderOutput{
		RefundID:      res.OutRefundNo,
		OutRefundNo:   res.RefundID,
		OrderID:       res.OutTradeNo,
		OutTradeNo:    res.OrderID,
		CreateTime:    res.CreateTime,
		RefundTime:    res.RefundTime,
		RefundStatus:  res.RefundStatus,
		RefundDesc:    res.RefundDesc,
		OrderAmount:   s.wxAmountToAmount(res.Amount.OrderAmount),
		RefundAmount:  s.wxAmountToAmount(res.Amount.RefundAmount),
		WxPayRefundID: res.WxPayRefundID,
	}
	return out, nil
}

const (
	RelationTypeSupplier        = "RELATION_TYPE_SUPPLIER"         // 供应商
	RelationTypeDistributor     = "RELATION_TYPE_DISTRIBUTOR"      // 分销商
	RelationTypeServiceProvider = "RELATION_TYPE_SERVICE_PROVIDER" // 服务商
	RelationTypePlatform        = "RELATION_TYPE_PLATFORM"         // 平台
	RelationTypeOthers          = "RELATION_TYPE_OTHERS"           // 其他
)

const (
	PayeeTypeExternalUser     = "PAYEE_TYPE_EXTERNAL_USER"     // 外部用户
	PayeeTypeExternalMerchant = "PAYEE_TYPE_EXTERNAL_MERCHANT" // 外部商户
)

func (s *sMiniProgram) AddProfitSharingAccount(ctx context.Context, in *model.WechatB2bAddProfitSharingAccountInput) error {
	instance, err := s.instance(ctx)
	if err != nil {
		return err
	}

	res, err := instance.B2B.AddProfitSharingAccount(ctx, &request.AddProfitSharingAccountReq{
		ProfitSharingRelationType: RelationTypeOthers,
		PayeeType:                 PayeeTypeExternalUser,
		PayeeID:                   in.PayeeID, // todo 修改 openid
		PayeeName:                 in.PayeeName,
		Env:                       s.env(ctx),
	})
	if err != nil {
		return err
	}

	if res.ErrCode != "" && res.ErrCode != "0" {
		return gerror.Newf("code %s, msg %s", res.ErrCode, res.ErrMsg)
	}

	return nil
}

func (s *sMiniProgram) DelProfitSharingAccount(ctx context.Context, in *model.WechatB2bDelProfitSharingAccountInput) error {
	instance, err := s.instance(ctx)
	if err != nil {
		return err
	}

	res, err := instance.B2B.DelProfitSharingAccount(ctx, &request.DelProfitSharingAccountReq{
		PayeeType: PayeeTypeExternalUser,
		PayeeID:   in.PayeeID, // todo 修改 openid
		Env:       s.env(ctx),
	})
	if err != nil {
		return err
	}

	if res.ErrCode != "" && res.ErrCode != "0" {
		return gerror.Newf("code %s, msg %s", res.ErrCode, res.ErrMsg)
	}

	return nil
}

func (s *sMiniProgram) CreateProfitSharingOrder(ctx context.Context, in *model.WechatB2bCreateProfitSharingOrderInput) error {
	instance, err := s.instance(ctx)
	if err != nil {
		return err
	}

	res, err := instance.B2B.CreateProfitSharingOrder(ctx, &request.CreateProfitSharingOrderReq{
		MchID:           s.mcgId(ctx),
		OutTradeNo:      in.OrderId,
		ProfitFee:       s.amountToWxAmount(in.Amount),
		ReceiverType:    PayeeTypeExternalUser,
		ReceiverAccount: "ovT6h7QMfvdqnqnTwIT2LbU4sPz4",
	})
	if err != nil {
		return err
	}

	if res.ErrCode != "" && res.ErrCode != "0" {
		return gerror.Newf("code %s, msg %s", res.ErrCode, res.ErrMsg)
	}

	return nil
}

func (s *sMiniProgram) QueryProfitSharingOrder(ctx context.Context, in *model.WechatB2bQueryProfitSharingOrderInput) error {
	instance, err := s.instance(ctx)
	if err != nil {
		return err
	}

	res, err := instance.B2B.QueryProfitSharingOrder(ctx, &request.QueryProfitSharingOrderReq{
		MchID:           s.mcgId(ctx),
		OutTradeNo:      in.OrderId,
		ReceiverType:    PayeeTypeExternalUser,
		ReceiverAccount: "",
	})
	if err != nil {
		return err
	}

	if res.ErrCode != "" && res.ErrCode != "0" {
		return gerror.Newf("code %s, msg %s", res.ErrCode, res.ErrMsg)
	}

	return nil
}

func (s *sMiniProgram) QueryProfitSharingRemainAmt(ctx context.Context, in *model.WechatB2bQueryProfitSharingRemainAmtInput) (float64, error) {
	instance, err := s.instance(ctx)
	if err != nil {
		return 0, err
	}

	res, err := instance.B2B.QueryProfitSharingRemainAmt(ctx, &request.QueryProfitSharingRemainAmtReq{
		MchID:      s.mcgId(ctx),
		OutTradeNo: in.OrderId,
		Env:        s.env(ctx),
	})
	if err != nil {
		return 0, err
	}

	if res.ErrCode != "" && res.ErrCode != "0" {
		return 0, gerror.Newf("code %s, msg %s", res.ErrCode, res.ErrMsg)
	}

	return s.wxAmountToAmount(res.RemainAmt), nil
}

func (s *sMiniProgram) FinishProfitSharingOrder(ctx context.Context, in *model.WechatB2bFinishProfitSharingOrderInput) error {
	instance, err := s.instance(ctx)
	if err != nil {
		return err
	}

	res, err := instance.B2B.FinishProfitSharingOrder(ctx, &request.FinishProfitSharingOrderReq{
		MchID:      s.mcgId(ctx),
		OutTradeNo: in.OrderId,
	})
	if err != nil {
		return err
	}

	if res.ErrCode != "" && res.ErrCode != "0" {
		return gerror.Newf("code %s, msg %s", res.ErrCode, res.ErrMsg)
	}

	return nil
}

func (s *sMiniProgram) RefundProfitSharing(ctx context.Context, in *model.WechatB2bQueryProfitSharingOrderInput) error {
	instance, err := s.instance(ctx)
	if err != nil {
		return err
	}

	res, err := instance.B2B.RefundProfitSharing(ctx, &request.RefundProfitSharingReq{
		MchID:       s.mcgId(ctx),
		OutTradeNo:  in.OrderId,
		OutRefundNo: "",
		PayeeType:   "",
		PayeeID:     "",
		RefundAmt:   0,
	})
	if err != nil {
		return err
	}

	if res.ErrCode != "" && res.ErrCode != "0" {
		return gerror.Newf("code %s, msg %s", res.ErrCode, res.ErrMsg)
	}

	return nil
}

func (s *sMiniProgram) QueryRefundProfitSharingOrder(ctx context.Context, in *model.WechatB2bQueryProfitSharingOrderInput) error {
	instance, err := s.instance(ctx)
	if err != nil {
		return err
	}

	res, err := instance.B2B.QueryRefundProfitSharingOrder(ctx, &request.QueryRefundProfitSharingOrderReq{
		MchID:       s.mcgId(ctx),
		OutTradeNo:  in.OrderId,
		OutRefundNo: "",
		PayeeType:   "",
		PayeeID:     "",
	})
	if err != nil {
		return err
	}

	if res.ErrCode != "" && res.ErrCode != "0" {
		return gerror.Newf("code %s, msg %s", res.ErrCode, res.ErrMsg)
	}

	return nil
}

// GetRetailInfo 微信门店信息查询
func (s *sMiniProgram) GetRetailInfo(ctx context.Context, openId, mobilePhone string) (model.WechatB2bRetailInfoOutput, error) {
	instance, err := s.instance(ctx)
	if err != nil {
		return nil, err
	}
	type (
		req struct {
			OpenId      string `json:"openid,omitempty"`
			MobilePhone string `json:"mobile_phone,omitempty"`
		}
		res struct {
			ErrCode int                              `json:"errcode"`
			ErrMsg  string                           `json:"errmsg"`
			Info    []*model.WechatB2bRetailInfoItem `json:"info"`
		}
	)
	postBody, err := json.Marshal(req{OpenId: openId, MobilePhone: mobilePhone})
	if err != nil {
		return nil, err
	}
	signPost := string(postBody)

	r := new(res)
	_, err = instance.baseClient.HttpPostJson(ctx, "/wxa/business/getretailinfo", signPost, nil, nil, r)
	if err != nil {
		return nil, err
	}
	if r.ErrCode != 0 {
		return nil, gerror.Newf("code %d, msg %s", r.ErrCode, r.ErrMsg)
	}
	return r.Info, nil
}

// FetchBill 查询账单
// billDate 账单日期，格式:yyyymmdd,比如 20231102 不能查当天，只能查历史
func (s *sMiniProgram) FetchBill(ctx context.Context, billDate string) (*model.WechatB2bBillOutput, error) {
	instance, err := s.instance(ctx)
	if err != nil {
		return nil, err
	}
	type (
		req struct {
			MchID    string `json:"mchid"`
			BillDate string `json:"bill_date"`
		}
		res struct {
			ErrCode int    `json:"errcode"`
			ErrMsg  string `json:"errmsg"`
			*model.WechatB2bBill
		}
	)
	postBody, err := json.Marshal(req{MchID: s.mcgId(ctx), BillDate: billDate})
	if err != nil {
		return nil, err
	}
	signPost := string(postBody)
	paySign := kernel.CalcSignature("/retail/B2b/downloadbill"+"&"+signPost, s.MchAppKey(ctx))
	query := &object.StringMap{
		"pay_sig": paySign,
	}
	r := new(res)
	_, err = instance.baseClient.HttpPostJson(ctx, "/retail/B2b/downloadbill", signPost, query, nil, r)
	if err != nil {
		return nil, err
	}
	if r.ErrCode != 0 {
		return nil, gerror.Newf("code %d, msg %s", r.ErrCode, r.ErrMsg)
	}
	return r.WechatB2bBill, nil
}

// SendMessage 文档 https://developers.weixin.qq.com/miniprogram/dev/platform-capabilities/industry/B2b_store_assistant.html#_2-2-%E6%A8%A1%E6%9D%BF%E6%B6%88%E6%81%AF%E5%88%97%E8%A1%A8%E5%8F%8A%E4%B8%8B%E5%8F%91api
func (s *sMiniProgram) SendMessage(ctx context.Context, in *model.WechatSendMessageInput) error {
	instance, err := s.instance(ctx)
	if err != nil {
		return err
	}
	type (
		res struct {
			ErrCode int    `json:"errcode"`
			ErrMsg  string `json:"errmsg"`
		}
	)
	postBody, err := json.Marshal(in)
	if err != nil {
		return err
	}
	signPost := string(postBody)
	path := "/wxa/business/retailnotifybusiness"
	r := new(res)
	_, err = instance.baseClient.HttpPostJson(ctx, path, signPost, nil, nil, r)
	if err != nil {
		return err
	}
	if r.ErrCode != 0 {
		return gerror.Newf("code %d, msg %s", r.ErrCode, r.ErrMsg)
	}
	return nil
}
