package model

import "yinglianai.com/internal/model/entity"

// ProductEditStockInput 商品SKU表
type ProductEditStockInput struct {
	ItemId               uint64            `json:"item_id"`                  // SKU编号
	ItemQuantity         float64           `json:"item_quantity"`            // 商品库存
	BillTypeId           BillTypeEnum      `json:"bill_type_id"`             // 业务类别(ENUM):2750-入库;2700-出库
	StockTransportTypeId TransportTypeEnum `json:"stock_transport_type_id" ` // 库存类型(ENUM)
}

type ItemListOutput struct {
	Items   []*ItemOutput
	Page    int // 分页号码
	Total   int // 总页数
	Records int // 数据总数
	Size    int // 单页数量

	Assists      []*ProductAssistOutput `json:"assists"`
	ActivityBase *entity.ActivityBase   `json:"activity_base"`
}

// ItemOutput 商品展示使用
type ItemOutput struct {
	entity.ProductItem

	ProductStateId  uint   `json:"product_state_id"`  // 商品状态(ENUM):1001-正常;1002-下架仓库中;1003-待审核; 1000-违规禁售
	ProductId       uint64 `json:"product_id"`        // 产品编号
	ProductNumber   string `json:"product_number"`    // SPU货号:货号
	ProductName     string `json:"product_name"`      // 产品名称
	ItemSpecName    string `json:"item_spec_name"`    // Spec名称
	ProductTips     string `json:"product_tips"`      // 商品卖点:商品广告词
	StoreId         uint   `json:"store_id"`          // 店铺编号
	ProductImage    string `json:"product_image"`     // 商品主图
	ProductVideo    string `json:"product_video"`     // 产品视频
	TransportTypeId uint   `json:"transport_type_id"` // 选择售卖区域:完成售卖区域及运费设置
	ProductBuyLimit uint   `json:"product_buy_limit"` // 每人限购
	ActivityItemNum uint   `json:"activity_item_num"` // 活动产品数量
}
