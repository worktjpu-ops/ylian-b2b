// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// OrderItemInfo is the golang structure for table order_item_info.
type OrderItemInfo struct {
	OrderItemId uint64 `json:"order_item_id" orm:"order_item_id" ` // 会员价编号
	SkuSpec     string `json:"sku_spec"      orm:"sku_spec"      ` // 商品规格
	ItemUnit    string `json:"item_unit"     orm:"item_unit"     ` // 商品单位
	UnitName    string `json:"unit_name"     orm:"unit_name"     ` // 单位名称
}
