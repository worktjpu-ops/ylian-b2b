// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

// StoreCustomerScope is the golang structure for table store_customer_scope.
type StoreCustomerScope struct {
	ScopeId      int64  `json:"scope_id"       orm:"scope_id"       ` // 主键
	StoreId      uint   `json:"store_id"       orm:"store_id"       ` // 供应商编码
	BuyerStoreId uint   `json:"buyer_store_id" orm:"buyer_store_id" ` // 客户编码
	ScopeObj     string `json:"scope_obj"      orm:"scope_obj"      ` // 可见范围对象：tag 标签；store 店铺
	ScopeVal     int64  `json:"scope_val"      orm:"scope_val"      ` // 可见范围对象值
}
