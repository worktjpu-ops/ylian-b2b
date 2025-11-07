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

// StorePayActivity is the golang structure of table shop_store_pay_activity for DAO operations like Where/Data.
type StorePayActivity struct {
	g.Meta        `orm:"table:shop_store_pay_activity, do:true"`
	PayActivityId interface{} //
	StoreId       interface{} //
	PaymentTypeId interface{} //
	CashDiscount  interface{} //
	CreatedAt     *gtime.Time //
	UpdatedAt     *gtime.Time //
}

type StorePayActivityListInput struct {
	ml.BaseList
	Where StorePayActivity // 查询条件
}

type StorePayActivityListOutput struct {
	Items   []*entity.StorePayActivity // 列表
	Page    int                        // 分页号码
	Total   int                        // 总页数
	Records int                        // 数据总数
	Size    int                        // 单页数量
}
