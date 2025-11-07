package prms

import "yinglianai.com/internal/model"

const (
	AuthBuyerStat    model.AuthResEnum = "BuyerStat"    // 看数据
	AuthBuyerProduct model.AuthResEnum = "BuyerProduct" // 商品
	AuthBuyerMy      model.AuthResEnum = "BuyerMy"      // 我的

	AuthBuyerOrder        model.AuthResEnum = "BuyerOrder"        // 订单查询
	AuthBuyerOrderPay     model.AuthResEnum = "BuyerOrderPay"     // 订单支付
	AuthBuyerOrderReceive model.AuthResEnum = "BuyerOrderReceive" // 收货
	AuthBuyerOrderCancel  model.AuthResEnum = "BuyerOrderCancel"  // 订单取消
	AuthBuyerOrderReturn  model.AuthResEnum = "BuyerOrderReturn"  // 订单退货
	AuthBuyerCart         model.AuthResEnum = "BuyerCart"         // 采购清单
	AuthBuyerCartTpl      model.AuthResEnum = "BuyerCartTpl"      // 采购清单模板
	AuthBuyerComment      model.AuthResEnum = "BuyerComment"      // 评论

	AuthBuyerFavorite        model.AuthResEnum = "BuyerFavorite"        // 收藏
	AuthBuyerHistory         model.AuthResEnum = "BuyerHistory"         // 浏览历史
	AuthBuyerInvoice         model.AuthResEnum = "BuyerInvoice"         // 发票
	AuthBuyerDeliveryAddress model.AuthResEnum = "BuyerDeliveryAddress" // 发货地址
	AuthBuyerStore           model.AuthResEnum = "BuyerStore"           // 门店管理
	AuthBuyerEmployee        model.AuthResEnum = "BuyerEmployee"        // 员工管理
	AuthBuyerRole            model.AuthResEnum = "BuyerRole"            // 角色管理
	AuthBuyerRecharge        model.AuthResEnum = "BuyerRecharge"        // 充值
	AuthBuyerWithdraw        model.AuthResEnum = "BuyerWithdraw"        // 提现
	AuthBuyerActivity        model.AuthResEnum = "BuyerActivity"        // 权益卡
	AuthBuyerCustomer        model.AuthResEnum = "BuyerCustomer"        // 客户管理-已合作
	AuthBuyerCustomerApply   model.AuthResEnum = "BuyerCustomerApply"   // 客户管理-合作申请
	AuthBuyerStoreEntry      model.AuthResEnum = "BuyerStoreEntry"      // 入驻
)

var (
	BuyerManager = []model.AuthPerm{
		{AuthBuyerStat, []model.AuthActEnum{R, C, U, D}},
		{AuthBuyerProduct, []model.AuthActEnum{R, C, U, D}},
		{AuthBuyerMy, []model.AuthActEnum{R, C, U, D}},
		{AuthBuyerOrder, []model.AuthActEnum{R, C, U, D}},
		{AuthBuyerOrderPay, []model.AuthActEnum{R, C, U, D}},
		{AuthBuyerOrderReceive, []model.AuthActEnum{R, C, U, D}},
		{AuthBuyerOrderCancel, []model.AuthActEnum{R, C, U, D}},
		{AuthBuyerOrderReturn, []model.AuthActEnum{R, C, U, D}},
		{AuthBuyerCart, []model.AuthActEnum{R, C, U, D}},
		{AuthBuyerCartTpl, []model.AuthActEnum{R, C, U, D}},
		{AuthBuyerComment, []model.AuthActEnum{R, C, U, D}},
		{AuthBuyerFavorite, []model.AuthActEnum{R, C, U, D}},
		{AuthBuyerHistory, []model.AuthActEnum{R, C, U, D}},
		{AuthBuyerInvoice, []model.AuthActEnum{R, C, U, D}},
		{AuthBuyerDeliveryAddress, []model.AuthActEnum{R, C, U, D}},
		{AuthBuyerStore, []model.AuthActEnum{R, C, U, D}},
		{AuthBuyerRole, []model.AuthActEnum{R, C, U, D}},
		{AuthBuyerEmployee, []model.AuthActEnum{R, C, U, D}},
		{AuthBuyerRecharge, []model.AuthActEnum{R, C, U, D}},
		{AuthBuyerWithdraw, []model.AuthActEnum{R, C, U, D}},
		{AuthBuyerActivity, []model.AuthActEnum{R, C, U, D}},
		{AuthBuyerCustomer, []model.AuthActEnum{R, C, U, D}},
		{AuthBuyerCustomerApply, []model.AuthActEnum{R, C, U, D}},
		{AuthBuyerStoreEntry, []model.AuthActEnum{R, C, U, D}},
	}
	BuyerPurchase = []model.AuthPerm{
		{AuthBuyerStat, []model.AuthActEnum{R}},
		{AuthBuyerProduct, []model.AuthActEnum{R}},
		{AuthBuyerMy, []model.AuthActEnum{R, C, U, D}},
		{AuthBuyerOrder, []model.AuthActEnum{R, C}},
		{AuthBuyerOrderPay, []model.AuthActEnum{R}},
		{AuthBuyerOrderReceive, []model.AuthActEnum{R}},
		{AuthBuyerOrderCancel, []model.AuthActEnum{R}},
		{AuthBuyerOrderReturn, []model.AuthActEnum{R}},
		{AuthBuyerCart, []model.AuthActEnum{R}},
		{AuthBuyerStat, []model.AuthActEnum{R}},
		{AuthBuyerCartTpl, []model.AuthActEnum{R}},
		{AuthBuyerComment, []model.AuthActEnum{R, C, U}},
		{AuthBuyerHistory, []model.AuthActEnum{R, C, U}},
		{AuthBuyerHistory, []model.AuthActEnum{R}},
		{AuthBuyerInvoice, []model.AuthActEnum{R}},
		{AuthBuyerDeliveryAddress, []model.AuthActEnum{R}},
		{AuthBuyerStore, []model.AuthActEnum{R}},
		{AuthBuyerEmployee, []model.AuthActEnum{R}},
		{AuthBuyerRecharge, []model.AuthActEnum{R}},
		{AuthBuyerActivity, []model.AuthActEnum{R}},
		{AuthBuyerCustomer, []model.AuthActEnum{R}},
		{AuthBuyerCustomerApply, []model.AuthActEnum{R}},
		{AuthBuyerStoreEntry, []model.AuthActEnum{R}},
	}
	BuyerCook = []model.AuthPerm{
		{AuthBuyerStat, []model.AuthActEnum{R}},
		{AuthBuyerProduct, []model.AuthActEnum{R}},
		{AuthBuyerMy, []model.AuthActEnum{R, C, U, D}},
		{AuthBuyerOrder, []model.AuthActEnum{R, C}},
		{AuthBuyerOrderPay, []model.AuthActEnum{R}},
		{AuthBuyerOrderReceive, []model.AuthActEnum{R, C, U}},
		{AuthBuyerOrderCancel, []model.AuthActEnum{R}},
		{AuthBuyerOrderReturn, []model.AuthActEnum{R}},
		{AuthBuyerCart, []model.AuthActEnum{R}},
		{AuthBuyerStat, []model.AuthActEnum{R}},
		{AuthBuyerCartTpl, []model.AuthActEnum{R}},
		{AuthBuyerComment, []model.AuthActEnum{R, C, U}},
		{AuthBuyerFavorite, []model.AuthActEnum{R}},
		{AuthBuyerHistory, []model.AuthActEnum{R, C, U}},
		{AuthBuyerInvoice, []model.AuthActEnum{R}},
		{AuthBuyerDeliveryAddress, []model.AuthActEnum{R}},
		{AuthBuyerStore, []model.AuthActEnum{R}},
		{AuthBuyerEmployee, []model.AuthActEnum{R}},
		{AuthBuyerRecharge, []model.AuthActEnum{R}},
		{AuthBuyerActivity, []model.AuthActEnum{R}},
		{AuthBuyerCustomer, []model.AuthActEnum{R}},
		{AuthBuyerCustomerApply, []model.AuthActEnum{R}},
		{AuthBuyerStoreEntry, []model.AuthActEnum{R}},
	}
	BuyerFinance = []model.AuthPerm{
		{AuthBuyerStat, []model.AuthActEnum{R}},
		{AuthBuyerProduct, []model.AuthActEnum{R}},
		{AuthBuyerMy, []model.AuthActEnum{R, C, U, D}},
		{AuthBuyerOrder, []model.AuthActEnum{R, C}},
		{AuthBuyerOrderPay, []model.AuthActEnum{R, C, U}},
		{AuthBuyerOrderReceive, []model.AuthActEnum{R}},
		{AuthBuyerOrderCancel, []model.AuthActEnum{R}},
		{AuthBuyerOrderReturn, []model.AuthActEnum{R}},
		{AuthBuyerCart, []model.AuthActEnum{R}},
		{AuthBuyerStat, []model.AuthActEnum{R}},
		{AuthBuyerCartTpl, []model.AuthActEnum{R}},
		{AuthBuyerComment, []model.AuthActEnum{R, C, U}},
		{AuthBuyerFavorite, []model.AuthActEnum{R}},
		{AuthBuyerHistory, []model.AuthActEnum{R, C, U}},
		{AuthBuyerInvoice, []model.AuthActEnum{R}},
		{AuthBuyerDeliveryAddress, []model.AuthActEnum{R}},
		{AuthBuyerStore, []model.AuthActEnum{R}},
		{AuthBuyerEmployee, []model.AuthActEnum{R}},
		{AuthBuyerRecharge, []model.AuthActEnum{R, C, U}},
		{AuthBuyerWithdraw, []model.AuthActEnum{R, C, U}},
		{AuthBuyerActivity, []model.AuthActEnum{R}},
		{AuthBuyerCustomer, []model.AuthActEnum{R}},
		{AuthBuyerCustomerApply, []model.AuthActEnum{R}},
		{AuthBuyerStoreEntry, []model.AuthActEnum{R}},
	}
	BuyerClerk = []model.AuthPerm{
		{AuthBuyerStat, []model.AuthActEnum{R}},
		{AuthBuyerProduct, []model.AuthActEnum{R}},
		{AuthBuyerMy, []model.AuthActEnum{R, C, U, D}},
		{AuthBuyerOrder, []model.AuthActEnum{R, C}},
		{AuthBuyerOrderPay, []model.AuthActEnum{R}},
		{AuthBuyerOrderReceive, []model.AuthActEnum{R}},
		{AuthBuyerOrderCancel, []model.AuthActEnum{R}},
		{AuthBuyerOrderReturn, []model.AuthActEnum{R}},
		{AuthBuyerCart, []model.AuthActEnum{R}},
		{AuthBuyerStat, []model.AuthActEnum{R}},
		{AuthBuyerCartTpl, []model.AuthActEnum{R}},
		{AuthBuyerComment, []model.AuthActEnum{R, C, U}},
		{AuthBuyerFavorite, []model.AuthActEnum{R}},
		{AuthBuyerHistory, []model.AuthActEnum{R, C, U}},
		{AuthBuyerInvoice, []model.AuthActEnum{R}},
		{AuthBuyerDeliveryAddress, []model.AuthActEnum{R}},
		{AuthBuyerStore, []model.AuthActEnum{R}},
		{AuthBuyerEmployee, []model.AuthActEnum{R}},
		{AuthBuyerRecharge, []model.AuthActEnum{R}},
		{AuthBuyerActivity, []model.AuthActEnum{R}},
		{AuthBuyerCustomer, []model.AuthActEnum{R}},
		{AuthBuyerCustomerApply, []model.AuthActEnum{R}},
		{AuthBuyerStoreEntry, []model.AuthActEnum{R}},
	}
)
