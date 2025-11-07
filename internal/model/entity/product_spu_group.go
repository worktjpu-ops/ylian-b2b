// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// ProductSpuGroup is the golang structure for table product_item_group.
type ProductSpuGroup struct {
	ProductId int64 `json:"product_id"  orm:"product_id"  ` // 商品编码
	GroupId   int64 `json:"group_id" orm:"group_id" `       // 标签编码
}
