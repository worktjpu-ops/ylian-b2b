package model

import (
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

//type SelectVo struct {
//	Value  uint   `json:"value"`
//	Label  string `json:"label"`
//	Enable bool   `json:"enable"`
//	Ext1   string `json:"ext1"`
//	Ext2   string `json:"ext2"`
//}

type StoreConfigListInput struct {
	ml.BaseList
	Where do.StoreConfig // 查询条件
}

type StoreConfigInput struct {
	MyStoreId       uint
	CustomerStoreId uint
}

type StoreConfigEditInput struct {
	MyStoreId       uint
	CustomerStoreId uint
	Value           string
}

type StoreUpdateIsEnablePayInput struct {
	StoreId              uint  `json:"-"`
	IsEnableOnlinePay    *bool `json:"is_enable_online_pay" key:"pay.is_enable_online_pay"`       // 在线支付开关, 总开关
	IsEnableMoneyPay     *bool `json:"is_enable_money_pay" key:"pay.is_enable_money_pay"`         // 是否启用余额支付
	IsEnableWechatPay    *bool `json:"is_enable_wechat_pay" key:"pay.is_enable_wechat_pay"`       // 是否启用微信支付
	IsEnableAlipayPay    *bool `json:"is_enable_alipay_pay" key:"pay.is_enable_alipay_pay"`       // 是否启用支付宝支付
	IsEnableBankTransfer *bool `json:"is_enable_bank_transfer" key:"pay_is_enable_bank_transfer"` // 是否启用银行卡转账支付
	IsEnableOfflinePay   *bool `json:"is_enable_offline_pay" key:"pay.is_enable_offline_pay"`     // 是否启用线下支付
	IsEnableCreditPay    *bool `json:"is_enable_credit_pay" key:"pay.is_enable_credit_pay"`       // 赊账支付开关
	IsEnableDeliveryPay  *bool `json:"is_enable_delivery_pay" key:"pay.is_enable_delivery_pay"`   // 货到付款开关
}

type StoreConfigListOutput = ml.Pagination[*entity.StoreConfig]

type StoreConfigPaymentTypeOutput struct {
	IsEnableOnlinePay bool `json:"is_enable_online_pay" key:"pay.is_enable_online_pay"` // 在线支付开关, 总开关
	// 支付方式-现款支付
	IsEnableMoneyPay     bool `json:"is_enable_money_pay" key:"pay.is_enable_money_pay"`         // 是否启用余额支付
	IsEnableWechatPay    bool `json:"is_enable_wechat_pay" key:"pay.is_enable_wechat_pay"`       // 是否启用微信支付
	IsEnableAlipayPay    bool `json:"is_enable_alipay_pay" key:"pay.is_enable_alipay_pay"`       // 是否启用支付宝支付
	IsEnableBankTransfer bool `json:"is_enable_bank_transfer" key:"pay_is_enable_bank_transfer"` // 是否启用银行卡转账支付
	IsEnableOfflinePay   bool `json:"is_enable_offline_pay" key:"pay.is_enable_offline_pay"`     // 是否启用线下支付
	// 支付方式-赊账支付
	IsEnableCreditPay bool `json:"is_enable_credit_pay" key:"pay.is_enable_credit_pay"` // 赊账支付开关
	// 支付方式-货到付款
	IsEnableDeliveryPay bool `json:"is_enable_delivery_pay" key:"pay.is_enable_delivery_pay"` // 货到付款开关
}
