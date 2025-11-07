package shop

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model"
)

// ---------------------------------------------------------------------------------------------------------------------
// 通用配置管理: 获取结算方式详情接口
// ---------------------------------------------------------------------------------------------------------------------

type SellerPaymentTypeReq struct {
	g.Meta `path:"/shop/config/paymentType/my" tags:"店铺配置管理" method:"get" summary:"获取结算方式详情接口" auth:"res:SellerConfig:r"`
}

type SellerPaymentTypeRes model.StoreConfigPaymentTypeOutput

// ---------------------------------------------------------------------------------------------------------------------
// 配置管理: 设置货到付款的开关
// ---------------------------------------------------------------------------------------------------------------------

type SellerPayAfterDeliveryReq struct {
	g.Meta `path:"/shop/config/paymentType/status" tags:"店铺配置管理" method:"post" summary:"设置结算方式开关" auth:"res:SellerConfig:c"`

	IsEnableMoneyPay     *bool `json:"is_enable_money_pay" key:"pay.is_enable_money_pay"`         // 是否启用余额支付
	IsEnableWechatPay    *bool `json:"is_enable_wechat_pay" key:"pay.is_enable_wechat_pay"`       // 是否启用微信支付
	IsEnableAlipayPay    *bool `json:"is_enable_alipay_pay" key:"pay.is_enable_alipay_pay"`       // 是否启用支付宝支付
	IsEnableBankTransfer *bool `json:"is_enable_bank_transfer" key:"pay_is_enable_bank_transfer"` // 是否启用银行卡转账支付
	IsEnableOfflinePay   *bool `json:"is_enable_offline_pay" key:"pay.is_enable_offline_pay"`     // 是否启用线下支付
	IsEnableCreditPay    *bool `json:"is_enable_credit_pay" key:"pay.is_enable_credit_pay"`       // 赊账支付开关
	IsEnableDeliveryPay  *bool `json:"is_enable_delivery_pay" key:"pay.is_enable_delivery_pay"`   // 货到付款开关
}

type SellerPayAfterDeliveryRes struct{}

// ---------------------------------------------------------------------------------------------------------------------
// 通用配置管理: 获取结算方式详情接口
// ---------------------------------------------------------------------------------------------------------------------

type SellerSettlementTypeReq struct {
	g.Meta `path:"/shop/config/settlementType" tags:"店铺配置管理" method:"get" summary:"获取结算方式详情接口" auth:"res:SellerConfig:r"`

	BuyerStoreId uint `json:"buyer_store_id"    v:"required#请输入客户编号"` // 客户
}

type SellerSettlementTypeRes string
