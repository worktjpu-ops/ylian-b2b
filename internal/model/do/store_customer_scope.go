// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// StoreCustomerScope is the golang structure of table shop_store_customer_scope for DAO operations like Where/Data.
type StoreCustomerScope struct {
	g.Meta       `orm:"table:shop_store_customer_scope, do:true"`
	ScopeId      interface{} // 主键
	StoreId      interface{} // 供应商编码
	BuyerStoreId interface{} // 客户编码
	ScopeObj     interface{} // 可见范围对象：tag 标签；store 店铺
	ScopeVal     interface{} // 可见范围对象值
}

type StoreCustomerScopeListInput struct {
	ml.BaseList
	Where StoreCustomerScope // 查询条件
}

type StoreCustomerScopeListOutput struct {
	Items   []*entity.StoreCustomerScope // 列表
	Page    int                          // 分页号码
	Total   int                          // 总页数
	Records int                          // 数据总数
	Size    int                          // 单页数量
}
