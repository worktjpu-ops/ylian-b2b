package model

import (
	"yinglianai.com/utility/core/ml"
)

type Timeline struct {
	Key string  `json:"x"`
	Val float64 `json:"y"`
}

// ---------------------------------------------------------------------------------------------------------------------
// 采购额曲线图
// ---------------------------------------------------------------------------------------------------------------------

type BuyerAnalyticsInput struct {
	TimeRange
	BuyerStoreId uint `json:"buyer_store_id"`
}

type OrderAmountTimeline struct {
	Amount    []*Timeline `json:"amount"`
	AvgAmount []*Timeline `json:"avg_amount"`
}

// ---------------------------------------------------------------------------------------------------------------------
// 商品价格对比
// ---------------------------------------------------------------------------------------------------------------------

type BuyerPtPriceCmpInput struct {
	ml.BaseList
	TimeRange
	BuyerStoreId uint `json:"buyer_store_id"`
}

type BuyerPtPriceCmpOutput struct {
	Items   []*BuyerPtPriceCmpVo
	Page    int // 分页号码
	Total   int // 总页数
	Records int // 数据总数
	Size    int // 单页数量
}

type BuyerPtPriceCmpVo struct {
	ItemId             uint64  `json:"item_id"                          ` // 货品编号
	ItemName           string  `json:"item_name"                        ` // 商品名称
	OrderItemId        uint64  `json:"order_item_id"                    ` // 编号
	OrderItemImage     string  `json:"order_item_image"                 ` // 商品图片
	OrderItemSalePrice float64 `json:"order_item_sale_price"            ` // 商品实际成交价单价
	OrderItemAmount    float64 `json:"order_item_amount"                ` // 商品实际总金额: order_item_sale_price * order_item_quantity

	AvgPrice  float64 `json:"avg_price"              ` // 商品市场平均价格
	PriceRate float64 `json:"price_rate"             ` // 价格率: (order_item_sale_price - AvgPrice) / AvgPrice * 100

}
