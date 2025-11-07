package entity

// ProductBase is the golang structure for table product_base.
type ProductBase struct {
	ProductId             uint64  `json:"product_id"              ` // 产品编号
	ProductNumber         string  `json:"product_number"          ` // SPU货号:货号
	ProductName           string  `json:"product_name"            ` // 产品名称
	ProductTips           string  `json:"product_tips"            ` // 商品卖点:商品广告词
	StoreId               uint    `json:"store_id"                ` // 店铺编号
	ProductImage          string  `json:"product_image"           ` // 商品主图
	ProductVideo          string  `json:"product_video"           ` // 产品视频
	TransportTypeId       uint    `json:"transport_type_id"       ` // 选择售卖区域:完成售卖区域及运费设置
	ProductBuyLimit       uint    `json:"product_buy_limit"       ` // 每人限购
	ProductCommissionRate float64 `json:"product_commission_rate" ` // 平台佣金比率
}
