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

// StoreCoCity is the golang structure of table shop_store_co_city for DAO operations like Where/Data.
type StoreCoCity struct {
	g.Meta     `orm:"table:shop_store_co_city, do:true"`
	CoId       interface{} // 合作城市编号
	StoreId    interface{} // 店铺编号
	ProvinceId interface{} // 省编号
	Province   interface{} // 省份
	CityId     interface{} // 市编号
	City       interface{} // 市
	CreatedAt  *gtime.Time //
	UpdatedAt  *gtime.Time //
}

type StoreCoCityListInput struct {
	ml.BaseList
	Where StoreCoCity // 查询条件
}

type StoreCoCityListOutput struct {
	Items   []*entity.StoreCoCity // 列表
	Page    int                   // 分页号码
	Total   int                   // 总页数
	Records int                   // 数据总数
	Size    int                   // 单页数量
}
