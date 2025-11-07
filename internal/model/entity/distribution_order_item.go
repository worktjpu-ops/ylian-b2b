package entity

// DistributionOrderItem is the golang structure for table distribution_order_item.
type DistributionOrderItem struct {
	UoiId                     uint    `json:"uoi_id"                      ` // 订单收益编号
	UserId                    uint    `json:"user_id"                     ` // 用户编号
	OrderId                   string  `json:"order_id"                    ` // 订单编号
	ProductId                 uint64  `json:"product_id"                  ` // 商品编号
	ItemId                    uint64  `json:"item_id"                     ` // 商品SKU
	UoiBuyCommission          float64 `json:"uoi_buy_commission"          ` // 推广员佣金
	UoiDirectsellerCommission float64 `json:"uoi_directseller_commission" ` // 销售员佣金
	UoiDistributorCommission  float64 `json:"uoi_distributor_commission"  ` // 分销商收益-本店销售获取差价
	BuyerUserId               uint    `json:"buyer_user_id"               ` // 买家编号
	UoiLevel                  uint    `json:"uoi_level"                   ` // 等级
	UoiTime                   uint64  `json:"uoi_time"                    ` // 时间
	UoiActive                 bool    `json:"uoi_active"                  ` // 是否有效(BOOL):0-未生效;1-有效
	StoreId                   uint    `json:"store_id"                    ` // 店铺编号
	UoiIsPaid                 bool    `json:"uoi_is_paid"                 ` // 是否有效(BOOL):0-未支付;1-已支付
	UoiReceivetime            int64   `json:"uoi_receivetime"             ` // 收货时间
}
