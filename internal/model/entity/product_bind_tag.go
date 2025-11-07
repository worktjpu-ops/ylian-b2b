// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// ProductBindTag is the golang structure for table product_bind_tag.
type ProductBindTag struct {
	ProductId int64 `json:"product_id" orm:"product_id" ` // 商品编码
	TagId     int64 `json:"tag_id"     orm:"tag_id"     ` // 标签编码
}
