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

// StoreTag is the golang structure of table shop_store_tag for DAO operations like Where/Data.
type StoreTag struct {
	g.Meta    `orm:"table:shop_store_tag, do:true"`
	TagId     interface{} // 分组编号
	TagName   interface{} // 分组名称
	StoreId   interface{} // 供应商编号
	SellerId  interface{} // 供应商用户
	TagState  interface{} // 标签状态： 10启用中 20已禁用
	CreatedAt *gtime.Time //
	UpdatedAt *gtime.Time //
	FreeState interface{} // 权益类型：0 无；10 包邮
}

type StoreTagListInput struct {
	ml.BaseList
	Where StoreTag // 查询条件
}

type StoreTagListOutput struct {
	Items   []*entity.StoreTag // 列表
	Page    int                // 分页号码
	Total   int                // 总页数
	Records int                // 数据总数
	Size    int                // 单页数量
}
