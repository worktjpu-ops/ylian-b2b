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

// StoreBusCategory is the golang structure of table shop_store_bus_category for DAO operations like Where/Data.
type StoreBusCategory struct {
	g.Meta     `orm:"table:shop_store_bus_category, do:true"`
	CoId       interface{} // 合作城市编号
	StoreId    interface{} // 店铺编号
	CategoryId interface{} // 经营平类编号
	CreatedAt  *gtime.Time //
	UpdatedAt  *gtime.Time //
}

type StoreBusCategoryListInput struct {
	ml.BaseList
	Where StoreBusCategory // 查询条件
}

type StoreBusCategoryListOutput struct {
	Items   []*entity.StoreBusCategory // 列表
	Page    int                        // 分页号码
	Total   int                        // 总页数
	Records int                        // 数据总数
	Size    int                        // 单页数量
}
