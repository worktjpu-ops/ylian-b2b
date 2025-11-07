// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// StoreCustomer is the golang structure for table store_customer.
type StoreCustomer struct {
	CustomerId     int64       `json:"customer_id"       orm:"customer_id"       ` // 客户编号
	BuyerStoreId   uint        `json:"buyer_store_id"    orm:"buyer_store_id" `    // 用户店铺编号
	StoreId        uint        `json:"store_id"          orm:"store_id"          ` // 店铺编号
	CustomerSource string      `json:"customer_source"   orm:"customer_source"   ` // 客户来源：ShareCode 分享码；Create 创建;GroupEffect 集团关联
	ShareCode      string      `json:"share_code"        orm:"share_code"        ` // 分享码
	BuyerId        int64       `json:"buyer_id"          orm:"buyer_id"     `      // 用户编号
	SellerId       int64       `json:"seller_id"         orm:"seller_id"   `       // 客户创建者
	CreatedAt      *gtime.Time `json:"created_at"        orm:"created_at"        ` // 创建时间
	UpdatedAt      *gtime.Time `json:"updated_at"        orm:"updated_at"        ` // 更新时间
	SalesManId     uint        `json:"salesman_id"       orm:"salesman_id"   `     // 业务员
	VisibleScope   string      `json:"visible_scope"     orm:"visible_scope"   `   // 可见范围：ALL 全部可见;SELF 独享;GROUP 共享

}
