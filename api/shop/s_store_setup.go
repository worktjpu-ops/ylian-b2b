package shop

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model/entity"
)

// ---------------------------------------------------------------------------------------------------------------------
// 配置管理: 获取配置详情接口
// ---------------------------------------------------------------------------------------------------------------------

type SellerSetupReq struct {
	g.Meta `path:"/shop/setup" tags:"配置管理" method:"get" summary:"获取配置详情接口" auth:"res:SellerSetup:r"`
}

type SellerSetupRes entity.StoreSetup

// ---------------------------------------------------------------------------------------------------------------------
// 配置管理: 新增
// ---------------------------------------------------------------------------------------------------------------------

type SellerOrderProcessSetupSaveReq struct {
	g.Meta `path:"/shop/orderProcess/setup/save" tags:"配置管理" method:"post" summary:"订单流程配置新增接口" auth:"res:SellerSetup:c"`

	OrderProcess        []uint `json:"order_process"          ` // 订单流程
	ReturnProcess       []uint `json:"return_process"         ` // 退货流程
	OrderFullPayAudit   bool   `json:"order_full_pay_audit"   ` // 订单支付全款时自动审核通过
	OrderFullPayFinance bool   `json:"order_full_pay_finance" ` // 订单支付全款时自动审核通过
}
type SellerOrderSetupSaveReq struct {
	g.Meta `path:"/shop/order/setup/save" tags:"配置管理" method:"post" summary:"订单基础配置新增接口" auth:"res:SellerSetup:c"`

	SplitOrder         bool `json:"split_order"            ` // 是否自动拆单
	ShippedExpired     int  `json:"shipped_expired"        ` // 订单发货超时
	ShippedWillExpired int  `json:"shipped_will_expired"   ` // 订单发货即将超时
}
type SellerCustomerSetupSaveReq struct {
	g.Meta `path:"/shop/customer/setup/save" tags:"配置管理" method:"post" summary:"客户配置新增接口" auth:"res:SellerSetup:c"`

	FriendApplyAudit bool `json:"friend_apply_audit"     ` // 好友申请自动通过
}

type SellerSetupSaveRes struct{}
