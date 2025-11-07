package entity

// UserCart is the golang structure for table user_cart.
type UserCart struct {
	CartId         uint64  `json:"cart_id"          ` // 编号
	UserId         uint    `json:"user_id"          ` // 买家编号
	StoreId        uint    `json:"store_id"         ` // 店铺编号
	ChainId        uint    `json:"chain_id"         ` // 门店编号
	ProductId      uint64  `json:"product_id"       ` // 产品编号
	ItemId         uint64  `json:"item_id"          ` // 商品编号
	CartQuantity   float64 `json:"cart_quantity"    ` // 购买商品数量
	CartType       uint    `json:"cart_type"        ` // 购买类型(ENUM):1-购买; 2-积分兑换; 3-赠品; 4-活动促销
	ActivityId     uint    `json:"activity_id"      ` // 活动Id-加价购等等加入购物的需要提示
	ActivityItemId uint64  `json:"activity_item_id" ` // 加入购物车所属活动Item编号
	CartSelect     bool    `json:"cart_select"      ` // 选中状态(BOOL):0-未选;1-已选
	CartTtl        uint64  `json:"cart_ttl"         ` // 有效时间戳
	CartTime       uint64  `json:"cart_time"        ` // 添加时间戳
	CartFile       string  `json:"cart_file"        ` // 文件
	Version        uint    `json:"version"          ` // 版本
}
