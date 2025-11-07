// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// ProductSpecItem is the golang structure for table product_spec_item.
type ProductSpecItem struct {
	SpecItemId   int64  `json:"spec_item_id"   orm:"spec_item_id"   ` // 规格值编号
	ItemId       int64  `json:"item_id"        orm:"item_id"        ` // 商品SKU编号
	ProductId    int64  `json:"product_id"     orm:"product_id"     ` // 产品编号
	StoreId      uint   `json:"store_id"       orm:"store_id"       ` // 店铺编号
	SpecId       int64  `json:"spec_id"        orm:"spec_id"        ` // 规格编号
	SpecItemName string `json:"spec_item_name" orm:"spec_item_name" ` // 规格值名称
}
