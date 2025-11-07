package entity

// StoreTransportItem is the golang structure for table store_transport_item.
type StoreTransportItem struct {
	TransportItemId           uint    `json:"transport_item_id"            ` // 编号
	TransportTypeId           uint    `json:"transport_type_id"            ` // 自定义物流模板编号
	TransportItemDefaultNum   uint    `json:"transport_item_default_num"   ` // 默认数量
	TransportItemDefaultPrice float64 `json:"transport_item_default_price" ` // 默认运费
	TransportItemAddNum       uint    `json:"transport_item_add_num"       ` // 增加数量
	TransportItemAddPrice     float64 `json:"transport_item_add_price"     ` // 增加运费
	TransportItemCityIds      string  `json:"transport_item_city_ids"      ` // 区域城市id(DOT):分区域全国都可售卖使用 * 代替id 价格需要根据重量等等计算物流费用
}
