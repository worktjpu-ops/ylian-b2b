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

// CoCity is the golang structure of table sys_co_city for DAO operations like Where/Data.
type CoCity struct {
	g.Meta     `orm:"table:sys_co_city, do:true"`
	CoId       interface{} // 合作城市编号
	ProvinceId interface{} // 省编号
	Province   interface{} // 省份
	CityId     interface{} // 市编号
	City       interface{} // 市
	CreatedAt  *gtime.Time //
	UpdatedAt  *gtime.Time //
}

type CoCityListInput struct {
	ml.BaseList
	Where CoCity // 查询条件
}

type CoCityListOutput struct {
	Items   []*entity.CoCity // 列表
	Page    int              // 分页号码
	Total   int              // 总页数
	Records int              // 数据总数
	Size    int              // 单页数量
}
