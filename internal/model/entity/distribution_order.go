package entity

// DistributionOrder is the golang structure for table distribution_order.
type DistributionOrder struct {
	UoId                     uint    `json:"uo_id"                      ` // 订单收益编号
	UserId                   uint    `json:"user_id"                    ` // 用户编号:上级ID,获取佣金推广员
	OrderId                  string  `json:"order_id"                   ` // 订单编号
	UoBuyCommission          float64 `json:"uo_buy_commission"          ` // 推广员佣金
	UoDirectsellerCommission float64 `json:"uo_directseller_commission" ` // 销售员佣金
	BuyerUserId              uint    `json:"buyer_user_id"              ` // 买家编号
	StoreId                  uint    `json:"store_id"                   ` // 店铺编号
	UoLevel                  uint    `json:"uo_level"                   ` // 等级
	UoTime                   uint64  `json:"uo_time"                    ` // 时间
	UoActive                 uint    `json:"uo_active"                  ` // 是否有效(BOOL):0-未生效;1-有效
	UoRemark                 string  `json:"uo_remark"                  ` // 备注
	UoIsPaid                 uint    `json:"uo_is_paid"                 ` // 是否有效(BOOL):0-未支付;1-已支付
	UoPaytime                int64   `json:"uo_paytime"                 ` // 支付时间
	UoReceivetime            int64   `json:"uo_receivetime"             ` // 收货时间
}
