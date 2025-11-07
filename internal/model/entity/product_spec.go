// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// ProductSpec is the golang structure for table product_spec.
type ProductSpec struct {
	SpecId    int64  `json:"spec_id"    orm:"spec_id"    ` // 规格编号
	ProductId uint64 `json:"product_id" orm:"product_id" ` // 商品编号
	StoreId   uint   `json:"store_id"   orm:"store_id"   ` // 店铺编号
	SpecName  string `json:"spec_name"  orm:"spec_name"  ` // 规格名称
}
