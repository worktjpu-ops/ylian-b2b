package stock

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"yinglianai.com/internal/model"
)

// SellerPurchaseListPaymentReq 采购订单
type SellerPurchaseListPaymentReq struct {
	g.Meta  `path:"/stock/purchase/payment" tags:"供应商的采购" method:"get" summary:"采购订单支付列表" auth:"res:SellePurchasePayment:r"`
	OrderId string `json:"order_id" v:"required#请输入订单 id" dc:"订单ID"`
}

type SellerPurchaseListPaymentRes model.PurchaseListPaymentOutput

// SellerPurchaseStatPaymentReq 采购订单支付统计
type SellerPurchaseStatPaymentReq struct {
	g.Meta  `path:"/stock/purchase/payment/stat" tags:"供应商的采购" method:"get" summary:"采购订单支付统计" auth:"res:SellePurchasePayment:r"`
	OrderId string `json:"order_id" v:"required#请输入订单 id" dc:"订单ID"`
}

type SellerPurchaseStatPaymentRes model.PurchaseStatPaymentOutput

// SellerPurchaseAddPaymentReq 采购订单
type SellerPurchaseAddPaymentReq struct {
	g.Meta       `path:"/stock/purchase/payment/add" tags:"供应商的采购" method:"post" summary:"添加支付记录" auth:"res:SellePurchasePayment:c"`
	OrderId      string      `json:"order_id" v:"required#请输入订单 id"`
	PayAccountId int64       `json:"pay_account_id" v:"required|min:1#请选择结算账户|请选择结算账户"`
	Amount       float64     `json:"amount" v:"required|min:0.01#请输入支付金额"`
	PayTime      *gtime.Time `json:"pay_time"`
	Remark       string      `json:"remark"`
}

type SellerPurchaseAddPaymentRes model.PurchaseCreatePaymentOutput

// SellerPurchaseInvalidPaymentReq 采购订单
type SellerPurchaseInvalidPaymentReq struct {
	g.Meta     `path:"/stock/purchase/payment/invalid" tags:"供应商的采购" method:"post" summary:"作废支付记录" auth:"res:SellePurchasePayment:d"`
	OrderId    string `json:"order_id" v:"required#请输入订单 id"`
	PayId      int64  `json:"pay_id" v:"required#请输入支付 id"`
	VoidRemark string `json:"void_remark"`
}

type SellerPurchaseInvalidPaymentRes model.PurchaseListOutput
