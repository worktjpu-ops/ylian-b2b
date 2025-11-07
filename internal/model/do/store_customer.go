// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// StoreCustomer is the golang structure of table shop_store_customer for DAO operations like Where/Data.
type StoreCustomer struct {
	g.Meta         `orm:"table:shop_store_customer, do:true"`
	CustomerId     interface{} // 客户编号
	BuyerStoreId   interface{} // 用户店铺编号
	StoreId        interface{} // 店铺编号
	CustomerSource interface{} // 客户来源：ShareCode 分享码；Create 创建;GroupEffect 集团关联
	ShareCode      interface{} // 分享码
	BuyerId        interface{} // 用户编号
	SellerId       interface{} // 客户创建者
	CreatedAt      *gtime.Time // 创建时间
	UpdatedAt      *gtime.Time // 更新时间
	SalesMandId    interface{} // 业务员
	VisibleScope   interface{} // 可见范围：ALL 全部可见;SELF 独享;GROUP 共享
}

type StoreCustomerListInput struct {
	ml.BaseList
	Where StoreCustomer // 查询条件
}

type StoreCustomerListOutput struct {
	Items   []*entity.StoreCustomer // 列表
	Page    int                     // 分页号码
	Total   int                     // 总页数
	Records int                     // 数据总数
	Size    int                     // 单页数量
}
