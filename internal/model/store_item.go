package model

// StoreItemForOrderVo 店铺及商品信息结构体
type StoreItemForOrderVo struct {
	StoreId         uint                     `json:"store_id"`         // 店铺编号
	Items           []*ProductItemForOrderVo `json:"items"`            // 商品信息
	Activities      *SellerActivityDetailVo  `json:"activities"`       // 店铺活动
	RedemptionItems []*ActivitysVo           `json:"redemption_items"` // 提货券 @废弃
	VoucherItems    []*UserVoucherRes        `json:"voucher_items"`    // 优惠券 @废弃
	// 价格
	ProductAmount      float64 `json:"product_amount"`       // 商品原价总价
	MoneyItemAmount    float64 `json:"money_item_amount"`    // 单品优惠总价
	MoneyAmount        float64 `json:"money_amount"`         // 商品最终总价
	FreightAmount      float64 `json:"freight_amount"`       // 运费总价
	FreightFreeBalance float64 `json:"freight_free_balance"` // 还差N免运费
	DiscountAmount     float64 `json:"discount_amount"`      // 优惠总额度
	PointsAmount       float64 `json:"points_amount"`        // 需要总积分

	KindId    uint `json:"kind_id"`    // 订单类型
	IsVirtual bool `json:"is_virtual"` // 是否虚拟
}
