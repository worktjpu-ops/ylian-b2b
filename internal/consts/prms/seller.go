package prms

import "yinglianai.com/internal/model"

const (
	AuthSellerResource model.AuthResEnum = "Resource" // 产经

	AuthSellerStat    model.AuthResEnum = "SellerStat"    // 看数据
	AuthSellerProduct model.AuthResEnum = "SellerProduct" // 商品
	AuthSellerPtGroup model.AuthResEnum = "SellerPtGroup" // 商品分组
	AuthSellerPtTag   model.AuthResEnum = "SellerPtTag"   // 商品标签
	AuthSellerPtStat  model.AuthResEnum = "SellerPtStat"  // 商品统计
	AuthSellerMy      model.AuthResEnum = "SellerMy"      // 我的
	AuthSellerSetUp   model.AuthResEnum = "SellerSetup"   // 我的
	AuthSellerConfig  model.AuthResEnum = "SellerConfig"  // 通用配置

	AuthSellerOrder         model.AuthResEnum = "SellerOrder"         // 订单查询
	AuthSellerOrderPay      model.AuthResEnum = "SellerOrderPay"      // 订单支付
	AuthSellerOrderCancel   model.AuthResEnum = "SellerOrderCancel"   // 订单取消
	AuthSellerOrderReview   model.AuthResEnum = "SellerOrderReview"   // 订单取消
	AuthSellerOrderShipping model.AuthResEnum = "SellerOrderShipping" // 订单发货
	AuthSellerOrderReturn   model.AuthResEnum = "SellerOrderReturn"   // 订单退货
	AuthSellerLogistics     model.AuthResEnum = "SellerLogistics"     // 物流
	AuthSellerPickReturn    model.AuthResEnum = "SellerPickReturn"    // 退单

	AuthSellerStore           model.AuthResEnum = "SellerStore"           // 门店管理
	AuthSellerStoreEntry      model.AuthResEnum = "SellerStoreEntry"      // 入驻
	AuthSellerEmployee        model.AuthResEnum = "SellerEmployee"        // 员工管理
	AuthSellerInvoice         model.AuthResEnum = "SellerInvoice"         // 发票
	AuthSellerRole            model.AuthResEnum = "SellerRole"            // 角色管理
	AuthSellerShippingAddress model.AuthResEnum = "SellerShippingAddress" // 发货地址
	AuthSellerActivity        model.AuthResEnum = "SellerActivity"        // 权益卡
	AuthSellerCustomer        model.AuthResEnum = "SellerCustomer"        // 客户管理
	AuthSellerCustomerApply   model.AuthResEnum = "SellerCustomerApply"   // 客户申请管理
	AuthSellerTag             model.AuthResEnum = "SellerTag"             // 标签管理
	AuthSellerProtocolPrice   model.AuthResEnum = "SellerProtocolPrice"   // 协议价
	AuthSelleShareCode        model.AuthResEnum = "SelleShareCode"        // 分享吗
	AuthSellerSupplier        model.AuthResEnum = "SellerSupplier"        // 供应商管理
	AuthSellerWarehouse       model.AuthResEnum = "SellerWarehouse"       // 仓库管理
	AuthSelleStock            model.AuthResEnum = "SelleStock"            // 库存
	AuthSellerStocktaking     model.AuthResEnum = "SellerStocktaking"     // 库存盘点
	AuthSellePurchase         model.AuthResEnum = "SellePurchase"         // 采购
	AuthSellePurchaseReturn   model.AuthResEnum = "SellePurchaseReturn"   // 采购退单
	AuthSellePurchasePayment  model.AuthResEnum = "SellePurchasePayment"  // 采购支付
	AuthSelleBank             model.AuthResEnum = "SelleBank"             // 店铺银行账户
	AuthSelleWithdraw         model.AuthResEnum = "SelleWithdraw"         // 提现
)

var (
	SellerManager = []model.AuthPerm{
		{AuthSellerResource, []model.AuthActEnum{ALL}},
		{AuthSellerStat, []model.AuthActEnum{R, C, U, D}},
		{AuthSellerProduct, []model.AuthActEnum{R, C, U, D}},
		{AuthSellerPtGroup, []model.AuthActEnum{R, C, U, D}},
		{AuthSellerPtTag, []model.AuthActEnum{R, C, U, D}},
		{AuthSellerPtStat, []model.AuthActEnum{R, C, U, D}},
		{AuthSellerMy, []model.AuthActEnum{R, C, U, D}},
		{AuthSellerSetUp, []model.AuthActEnum{R, C, U, D}},
		{AuthSellerConfig, []model.AuthActEnum{R, C, U, D}},
		{AuthSellerOrder, []model.AuthActEnum{R, C, U, D}},
		{AuthSellerOrderPay, []model.AuthActEnum{R, C, U, D}},
		{AuthSellerOrderReview, []model.AuthActEnum{R, C, U, D}},
		{AuthSellerOrderCancel, []model.AuthActEnum{R, C, U, D}},
		{AuthSellerOrderShipping, []model.AuthActEnum{R, C, U, D}},
		{AuthSellerOrderReturn, []model.AuthActEnum{R, C, U, D}},
		{AuthSellerLogistics, []model.AuthActEnum{R, C, U, D}},
		{AuthSellerPickReturn, []model.AuthActEnum{R, C, U, D}},
		{AuthSellerStore, []model.AuthActEnum{R, C, U, D}},
		{AuthSellerEmployee, []model.AuthActEnum{R, C, U, D}},
		{AuthSellerInvoice, []model.AuthActEnum{R, C, U, D}},
		{AuthSellerRole, []model.AuthActEnum{R, C, U, D}},
		{AuthSellerShippingAddress, []model.AuthActEnum{R, C, U, D}},
		{AuthSellerActivity, []model.AuthActEnum{R, C, U, D}},
		{AuthSellerCustomer, []model.AuthActEnum{R, C, U, D}},
		{AuthSellerCustomerApply, []model.AuthActEnum{R, C, U, D}},
		{AuthSellerTag, []model.AuthActEnum{R, C, U, D}},
		{AuthSelleShareCode, []model.AuthActEnum{R, C, U, D}},
		{AuthSellerProtocolPrice, []model.AuthActEnum{R, C, U, D}},
		{AuthSellerStoreEntry, []model.AuthActEnum{R, C, U, D}},
		{AuthSellerSupplier, []model.AuthActEnum{R, C, U, D}},
		{AuthSellerWarehouse, []model.AuthActEnum{R, C, U, D}},
		{AuthSelleStock, []model.AuthActEnum{R, C, U, D}},
		{AuthSellerStocktaking, []model.AuthActEnum{R, C, U, D}},
		{AuthSellePurchase, []model.AuthActEnum{R, C, U, D}},
		{AuthSellePurchaseReturn, []model.AuthActEnum{R, C, U, D}},
		{AuthSellePurchasePayment, []model.AuthActEnum{R, C, U, D}},
		{AuthSelleBank, []model.AuthActEnum{R, C, U, D}},
		{AuthSelleWithdraw, []model.AuthActEnum{R, C, U, D}},
	}

	SellerProduct = []model.AuthPerm{
		{AuthSellerResource, []model.AuthActEnum{Scope}},
		{AuthSellerStat, []model.AuthActEnum{R}},
		{AuthSellerProduct, []model.AuthActEnum{R, C, U, D}},
		{AuthSellerPtGroup, []model.AuthActEnum{R, C, U, D}},
		{AuthSellerPtTag, []model.AuthActEnum{R, C, U, D}},
		{AuthSellerPtStat, []model.AuthActEnum{R}},
		{AuthSellerMy, []model.AuthActEnum{R, C, U, D}},
		{AuthSellerSetUp, []model.AuthActEnum{R}},
		{AuthSellerConfig, []model.AuthActEnum{R}},
		{AuthSellerOrder, []model.AuthActEnum{R}},
		{AuthSellerOrderPay, []model.AuthActEnum{R}},
		{AuthSellerOrderReview, []model.AuthActEnum{R}},
		{AuthSellerOrderCancel, []model.AuthActEnum{R}},
		{AuthSellerOrderShipping, []model.AuthActEnum{R}},
		{AuthSellerOrderReturn, []model.AuthActEnum{R}},
		{AuthSellerLogistics, []model.AuthActEnum{R}},
		{AuthSellerPickReturn, []model.AuthActEnum{R}},
		{AuthSellerStore, []model.AuthActEnum{R}},
		{AuthSellerEmployee, []model.AuthActEnum{R}},
		{AuthSellerInvoice, []model.AuthActEnum{R}},
		{AuthSellerRole, []model.AuthActEnum{R}},
		{AuthSellerShippingAddress, []model.AuthActEnum{R}},
		{AuthSellerActivity, []model.AuthActEnum{R}},
		{AuthSellerCustomer, []model.AuthActEnum{R}},
		{AuthSellerCustomerApply, []model.AuthActEnum{R}},
		{AuthSellerTag, []model.AuthActEnum{R}},
		{AuthSelleShareCode, []model.AuthActEnum{R}},
		{AuthSellerProtocolPrice, []model.AuthActEnum{R}},
		{AuthSellerStoreEntry, []model.AuthActEnum{R}},
		{AuthSellerSupplier, []model.AuthActEnum{R}},
		{AuthSellerWarehouse, []model.AuthActEnum{R}},
		{AuthSelleStock, []model.AuthActEnum{R, C, U, D}},
		{AuthSellerStocktaking, []model.AuthActEnum{R, C, U, D}},
	}

	SellerOrder = []model.AuthPerm{
		{AuthSellerResource, []model.AuthActEnum{Scope}},
		{AuthSellerStat, []model.AuthActEnum{R}},
		{AuthSellerProduct, []model.AuthActEnum{R}},
		{AuthSellerPtGroup, []model.AuthActEnum{R}},
		{AuthSellerPtTag, []model.AuthActEnum{R}},
		{AuthSellerPtStat, []model.AuthActEnum{R}},
		{AuthSellerMy, []model.AuthActEnum{R, C, U, D}},
		{AuthSellerSetUp, []model.AuthActEnum{R}},
		{AuthSellerConfig, []model.AuthActEnum{R}},
		{AuthSellerOrder, []model.AuthActEnum{R, C, U, D}},
		{AuthSellerOrderPay, []model.AuthActEnum{R, C, U, D}},
		{AuthSellerOrderReview, []model.AuthActEnum{R, C, U, D}},
		{AuthSellerOrderCancel, []model.AuthActEnum{R, C, U, D}},
		{AuthSellerOrderShipping, []model.AuthActEnum{R, C, U, D}},
		{AuthSellerOrderReturn, []model.AuthActEnum{R, C, U, D}},
		{AuthSellerLogistics, []model.AuthActEnum{R, C, U, D}},
		{AuthSellerPickReturn, []model.AuthActEnum{R, C, U, D}},
		{AuthSellerStore, []model.AuthActEnum{R}},
		{AuthSellerEmployee, []model.AuthActEnum{R}},
		{AuthSellerInvoice, []model.AuthActEnum{R}},
		{AuthSellerRole, []model.AuthActEnum{R}},
		{AuthSellerShippingAddress, []model.AuthActEnum{R}},
		{AuthSellerActivity, []model.AuthActEnum{R}},
		{AuthSellerCustomer, []model.AuthActEnum{R}},
		{AuthSellerCustomerApply, []model.AuthActEnum{R}},
		{AuthSellerTag, []model.AuthActEnum{R}},
		{AuthSelleShareCode, []model.AuthActEnum{R}},
		{AuthSellerProtocolPrice, []model.AuthActEnum{R}},
		{AuthSellerStoreEntry, []model.AuthActEnum{R}},
		{AuthSelleStock, []model.AuthActEnum{R}},
		{AuthSellerStocktaking, []model.AuthActEnum{R}},
	}

	SellerFinance = []model.AuthPerm{
		{AuthSellerResource, []model.AuthActEnum{ALL}},
		{AuthSellerStat, []model.AuthActEnum{R}},
		{AuthSellerProduct, []model.AuthActEnum{R}},
		{AuthSellerPtGroup, []model.AuthActEnum{R}},
		{AuthSellerPtTag, []model.AuthActEnum{R}},
		{AuthSellerPtStat, []model.AuthActEnum{R}},
		{AuthSellerMy, []model.AuthActEnum{R, C, U, D}},
		{AuthSellerSetUp, []model.AuthActEnum{R}},
		{AuthSellerConfig, []model.AuthActEnum{R}},
		{AuthSellerOrder, []model.AuthActEnum{R, C, U, D}},
		{AuthSellerOrderPay, []model.AuthActEnum{R, C, U, D}},
		{AuthSellerOrderReview, []model.AuthActEnum{R, C, U, D}},
		{AuthSellerOrderCancel, []model.AuthActEnum{R, C, U, D}},
		{AuthSellerOrderShipping, []model.AuthActEnum{R, C, U, D}},
		{AuthSellerOrderReturn, []model.AuthActEnum{R, C, U, D}},
		{AuthSellerLogistics, []model.AuthActEnum{R, C, U, D}},
		{AuthSellerPickReturn, []model.AuthActEnum{R, C, U, D}},
		{AuthSellerStore, []model.AuthActEnum{R}},
		{AuthSellerEmployee, []model.AuthActEnum{R}},
		{AuthSellerInvoice, []model.AuthActEnum{R}},
		{AuthSellerRole, []model.AuthActEnum{R}},
		{AuthSellerShippingAddress, []model.AuthActEnum{R}},
		{AuthSellerActivity, []model.AuthActEnum{R}},
		{AuthSellerCustomer, []model.AuthActEnum{R}},
		{AuthSellerCustomerApply, []model.AuthActEnum{R}},
		{AuthSellerTag, []model.AuthActEnum{R}},
		{AuthSelleShareCode, []model.AuthActEnum{R}},
		{AuthSellerProtocolPrice, []model.AuthActEnum{R}},
		{AuthSellerStoreEntry, []model.AuthActEnum{R}},
		{AuthSellerSupplier, []model.AuthActEnum{R}},
		{AuthSellerWarehouse, []model.AuthActEnum{R}},
		{AuthSelleStock, []model.AuthActEnum{R}},
		{AuthSellerStocktaking, []model.AuthActEnum{R}},
		{AuthSellePurchase, []model.AuthActEnum{R}},
		{AuthSellePurchaseReturn, []model.AuthActEnum{R}},
		{AuthSellePurchasePayment, []model.AuthActEnum{R}},
		{AuthSelleBank, []model.AuthActEnum{R}},
	}
	SellerSale = []model.AuthPerm{
		{AuthSellerResource, []model.AuthActEnum{Scope}},
		{AuthSellerStat, []model.AuthActEnum{R}},
		{AuthSellerProduct, []model.AuthActEnum{R}},
		{AuthSellerPtGroup, []model.AuthActEnum{R}},
		{AuthSellerPtTag, []model.AuthActEnum{R}},
		{AuthSellerPtStat, []model.AuthActEnum{R}},
		{AuthSellerMy, []model.AuthActEnum{R, C, U, D}},
		{AuthSellerSetUp, []model.AuthActEnum{R}},
		{AuthSellerConfig, []model.AuthActEnum{R}},
		{AuthSellerOrder, []model.AuthActEnum{R}},
		{AuthSellerOrderPay, []model.AuthActEnum{R}},
		{AuthSellerOrderReview, []model.AuthActEnum{R}},
		{AuthSellerOrderCancel, []model.AuthActEnum{R}},
		{AuthSellerOrderShipping, []model.AuthActEnum{R}},
		{AuthSellerOrderReturn, []model.AuthActEnum{R}},
		{AuthSellerLogistics, []model.AuthActEnum{R}},
		{AuthSellerPickReturn, []model.AuthActEnum{R}},
		{AuthSellerStore, []model.AuthActEnum{R}},
		{AuthSellerEmployee, []model.AuthActEnum{R}},
		{AuthSellerInvoice, []model.AuthActEnum{R}},
		{AuthSellerRole, []model.AuthActEnum{R}},
		{AuthSellerShippingAddress, []model.AuthActEnum{R}},
		{AuthSellerActivity, []model.AuthActEnum{R}},
		{AuthSellerCustomer, []model.AuthActEnum{R}},
		{AuthSellerCustomerApply, []model.AuthActEnum{R}},
		{AuthSellerTag, []model.AuthActEnum{R}},
		{AuthSelleShareCode, []model.AuthActEnum{R}},
		{AuthSellerProtocolPrice, []model.AuthActEnum{R}},
		{AuthSellerStoreEntry, []model.AuthActEnum{R}},
		{AuthSellerSupplier, []model.AuthActEnum{R}},
		{AuthSellerWarehouse, []model.AuthActEnum{R}},
		{AuthSelleStock, []model.AuthActEnum{R}},
		{AuthSellerStocktaking, []model.AuthActEnum{R}},
		{AuthSellePurchase, []model.AuthActEnum{R}},
		{AuthSellePurchaseReturn, []model.AuthActEnum{R}},
		{AuthSellePurchasePayment, []model.AuthActEnum{R}},
		{AuthSelleBank, []model.AuthActEnum{R}},
	}
	SellerPreSale = []model.AuthPerm{
		{AuthSellerResource, []model.AuthActEnum{Scope}},
		{AuthSellerStat, []model.AuthActEnum{R}},
		{AuthSellerProduct, []model.AuthActEnum{R}},
		{AuthSellerPtGroup, []model.AuthActEnum{R}},
		{AuthSellerPtTag, []model.AuthActEnum{R}},
		{AuthSellerPtStat, []model.AuthActEnum{R}},
		{AuthSellerMy, []model.AuthActEnum{R, C, U, D}},
		{AuthSellerSetUp, []model.AuthActEnum{R}},
		{AuthSellerConfig, []model.AuthActEnum{R}},
		{AuthSellerOrder, []model.AuthActEnum{R}},
		{AuthSellerOrderPay, []model.AuthActEnum{R}},
		{AuthSellerOrderReview, []model.AuthActEnum{R}},
		{AuthSellerOrderCancel, []model.AuthActEnum{R}},
		{AuthSellerOrderShipping, []model.AuthActEnum{R}},
		{AuthSellerOrderReturn, []model.AuthActEnum{R}},
		{AuthSellerLogistics, []model.AuthActEnum{R}},
		{AuthSellerPickReturn, []model.AuthActEnum{R}},
		{AuthSellerStore, []model.AuthActEnum{R}},
		{AuthSellerEmployee, []model.AuthActEnum{R}},
		{AuthSellerInvoice, []model.AuthActEnum{R}},
		{AuthSellerRole, []model.AuthActEnum{R}},
		{AuthSellerShippingAddress, []model.AuthActEnum{R}},
		{AuthSellerActivity, []model.AuthActEnum{R}},
		{AuthSellerCustomer, []model.AuthActEnum{R}},
		{AuthSellerCustomerApply, []model.AuthActEnum{R}},
		{AuthSellerTag, []model.AuthActEnum{R}},
		{AuthSelleShareCode, []model.AuthActEnum{R}},
		{AuthSellerProtocolPrice, []model.AuthActEnum{R}},
		{AuthSellerStoreEntry, []model.AuthActEnum{R}},
		{AuthSellerSupplier, []model.AuthActEnum{R}},
		{AuthSellerWarehouse, []model.AuthActEnum{R}},
		{AuthSelleStock, []model.AuthActEnum{R}},
		{AuthSellerStocktaking, []model.AuthActEnum{R}},
		{AuthSellePurchase, []model.AuthActEnum{R}},
		{AuthSellePurchaseReturn, []model.AuthActEnum{R}},
		{AuthSellePurchasePayment, []model.AuthActEnum{R}},
		{AuthSelleBank, []model.AuthActEnum{R}},
	}
	SellerCustomerSrv = []model.AuthPerm{
		{AuthSellerResource, []model.AuthActEnum{ALL}},
		{AuthSellerStat, []model.AuthActEnum{R}},
		{AuthSellerProduct, []model.AuthActEnum{R}},
		{AuthSellerPtGroup, []model.AuthActEnum{R}},
		{AuthSellerPtTag, []model.AuthActEnum{R}},
		{AuthSellerPtStat, []model.AuthActEnum{R}},
		{AuthSellerMy, []model.AuthActEnum{R, C, U, D}},
		{AuthSellerSetUp, []model.AuthActEnum{R}},
		{AuthSellerConfig, []model.AuthActEnum{R}},
		{AuthSellerOrder, []model.AuthActEnum{R}},
		{AuthSellerOrderPay, []model.AuthActEnum{R}},
		{AuthSellerOrderReview, []model.AuthActEnum{R}},
		{AuthSellerOrderCancel, []model.AuthActEnum{R}},
		{AuthSellerOrderShipping, []model.AuthActEnum{R}},
		{AuthSellerOrderReturn, []model.AuthActEnum{R}},
		{AuthSellerLogistics, []model.AuthActEnum{R}},
		{AuthSellerPickReturn, []model.AuthActEnum{R}},
		{AuthSellerStore, []model.AuthActEnum{R}},
		{AuthSellerEmployee, []model.AuthActEnum{R}},
		{AuthSellerInvoice, []model.AuthActEnum{R}},
		{AuthSellerRole, []model.AuthActEnum{R}},
		{AuthSellerShippingAddress, []model.AuthActEnum{R}},
		{AuthSellerActivity, []model.AuthActEnum{R}},
		{AuthSellerCustomer, []model.AuthActEnum{R}},
		{AuthSellerCustomerApply, []model.AuthActEnum{R}},
		{AuthSellerTag, []model.AuthActEnum{R}},
		{AuthSelleShareCode, []model.AuthActEnum{R}},
		{AuthSellerProtocolPrice, []model.AuthActEnum{R}},
		{AuthSellerStoreEntry, []model.AuthActEnum{R}},
		{AuthSellerSupplier, []model.AuthActEnum{R}},
		{AuthSellerWarehouse, []model.AuthActEnum{R}},
		{AuthSelleStock, []model.AuthActEnum{R}},
		{AuthSellerStocktaking, []model.AuthActEnum{R}},
		{AuthSellePurchase, []model.AuthActEnum{R}},
		{AuthSellePurchaseReturn, []model.AuthActEnum{R}},
		{AuthSellePurchasePayment, []model.AuthActEnum{R}},
		{AuthSelleBank, []model.AuthActEnum{R}},
	}
)
