package stock

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"yinglianai.com/internal/model"
)

// SellerPurchaseListReturnPaymentReq 采购退单
type SellerPurchaseListReturnPaymentReq struct {
	g.Meta  `path:"/stock/purchase/return/payment" tags:"供应商的采购" method:"get" summary:"采购退单支付列表" auth:"res:SellePurchasePayment:r"`
	OrderId string `json:"order_id" v:"required#请输入订单 id" dc:"订单ID"`
}

type SellerPurchaseListReturnPaymentRes model.PurchaseListPaymentOutput

// SellerPurchaseStatReturnPaymentReq 采购退单支付统计
type SellerPurchaseStatReturnPaymentReq struct {
	g.Meta  `path:"/stock/purchase/return/payment/stat" tags:"供应商的采购" method:"get" summary:"采购退单支付统计" auth:"res:SellePurchasePayment:r"`
	OrderId string `json:"order_id" v:"required#请输入订单 id" dc:"订单ID"`
}

type SellerPurchaseStatReturnPaymentRes model.PurchaseStatPaymentOutput

// SellerPurchaseAddReturnPaymentReq 采购退单
type SellerPurchaseAddReturnPaymentReq struct {
	g.Meta       `path:"/stock/purchase/return/payment/add" tags:"供应商的采购" method:"post" summary:"添加支付记录" auth:"res:SellePurchasePayment:c"`
	OrderId      string      `json:"order_id" v:"required#请输入订单 id"`
	PayAccountId int64       `json:"pay_account_id" v:"required|min:1#请选择结算账户|请选择结算账户"`
	Amount       float64     `json:"amount" v:"required|min:0.01#请输入支付金额"`
	PayTime      *gtime.Time `json:"pay_time"`
	Remark       string      `json:"remark"`
}

type SellerPurchaseAddReturnPaymentRes model.PurchaseCreatePaymentOutput

// SellerPurchaseInvalidReturnPaymentReq 采购退单
type SellerPurchaseInvalidReturnPaymentReq struct {
	g.Meta     `path:"/stock/purchase/return/payment/invalid" tags:"供应商的采购" method:"post" summary:"作废支付记录" auth:"res:SellePurchasePayment:d"`
	OrderId    string `json:"order_id" v:"required#请输入订单 id"`
	PayId      int64  `json:"pay_id" v:"required#请输入支付 id"`
	VoidRemark string `json:"void_remark"`
}

type SellerPurchaseInvalidReturnPaymentRes model.PurchaseListOutput
