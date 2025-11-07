// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// ProductItemUnit is the golang structure for table product_item_unit.
type ProductItemUnit struct {
	UnitId            int64   `json:"unit_id"      orm:"unit_id"      `               // 单位编码
	UnitName          string  `json:"unit_name"    orm:"unit_name"    `               //
	ItemId            uint64  `json:"item_id"      orm:"item_id"      `               // 商品SKU编号
	ProductId         uint64  `json:"product_id"   orm:"product_id"   `               // 产品编号
	StoreId           uint    `json:"store_id"     orm:"store_id"     `               // 店铺编号
	IsBase            bool    `json:"is_base"      orm:"is_base"      `               // 是否基础单位
	UnitPrice         float64 `json:"unit_price"   orm:"unit_price"   `               // 价格
	UnitRate          float64 `json:"unit_rate"    orm:"unit_rate"    `               // 单位转化关系
	ItemBarcode       string  `json:"item_barcode" orm:"item_barcode" `               // 条形码
	IsSale            bool    `json:"is_sale"      orm:"is_sale"      `               // 分销单位
	IsPurchase        bool    `json:"is_purchase"  orm:"is_purchase"  `               // 采购单位
	IsSaleDefault     bool    `json:"is_sale_default"     orm:"is_sale_default"     ` // 分销默认单位
	IsPurchaseDefault bool    `json:"is_purchase_default" orm:"is_purchase_default" ` // 采购默认单位
	CostPrice         float64 `json:"cost_price"          orm:"cost_price"          ` // 成本价
	MaxSalePrice      float64 `json:"max_sale_price"      orm:"max_sale_price"      ` // 最高售价
	MinSalePrice      float64 `json:"min_sale_price"      orm:"min_sale_price"      ` // 最低售价
}
