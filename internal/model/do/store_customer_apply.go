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

// StoreCustomerApply is the golang structure of table shop_store_customer_apply for DAO operations like Where/Data.
type StoreCustomerApply struct {
	g.Meta       `orm:"table:shop_store_customer_apply, do:true"`
	ApplyId      interface{} // 申请编号
	StoreId      interface{} // 供应商编号
	SellerId     interface{} // 供应商用户
	BuyerStoreId interface{} // 采购商编号
	BuyerId      interface{} // 采购商用户
	ApplyType    interface{} // 申请类型：b2s 采购商申请; s2b 供应商申请
	ApplyState   interface{} // 申请状态： 10 申请中; 20 已同意; 30 已拒绝
	CreatedAt    *gtime.Time //
	UpdatedAt    *gtime.Time //
}

type StoreCustomerApplyListInput struct {
	ml.BaseList
	Where StoreCustomerApply // 查询条件
}

type StoreCustomerApplyListOutput struct {
	Items   []*entity.StoreCustomerApply // 列表
	Page    int                          // 分页号码
	Total   int                          // 总页数
	Records int                          // 数据总数
	Size    int                          // 单页数量
}
