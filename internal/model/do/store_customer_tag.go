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

// StoreCustomerTag is the golang structure of table shop_store_customer_tag for DAO operations like Where/Data.
type StoreCustomerTag struct {
	g.Meta       `orm:"table:shop_store_customer_tag, do:true"`
	StoreId      interface{} // 供应商编号
	BuyerStoreId interface{} // 采购商编号
	TagId        interface{} // 分组编号
	CreatedAt    *gtime.Time //
	UpdatedAt    *gtime.Time //
}

type StoreCustomerTagListInput struct {
	ml.BaseList
	Where StoreCustomerTag // 查询条件
}

type StoreCustomerTagListOutput struct {
	Items   []*entity.StoreCustomerTag // 列表
	Page    int                        // 分页号码
	Total   int                        // 总页数
	Records int                        // 数据总数
	Size    int                        // 单页数量
}
