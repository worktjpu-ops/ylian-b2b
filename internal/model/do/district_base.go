package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// DistrictBase is the golang structure of table sys_district_base for DAO operations like Where/Data.
type DistrictBase struct {
	g.Meta           `orm:"table:sys_district_base, do:true"`
	DistrictId       interface{} // 地区编号
	DistrictName     interface{} // 地区名称
	DistrictParentId interface{} // 上级编号
	DistrictLevel    interface{} // 地区等级
	DistrictCitycode interface{} // 区号
	DistrictZipcode  interface{} // 邮编
	DistrictLng      interface{} // 经度
	DistrictLat      interface{} // 维度
	DistrictSort     interface{} // 地区排序
}

type DistrictBaseListInput struct {
	ml.BaseList
	Where DistrictBase // 查询条件
}

type DistrictBaseListOutput struct {
	Items   []*entity.DistrictBase // 列表
	Page    int                    // 分页号码
	Total   int                    // 总页数
	Records int                    // 数据总数
	Size    int                    // 单页数量
}

type DistrictBaseListKeyOutput struct {
	Items   []interface{} // 列表
	Page    int           // 分页号码
	Total   int           // 总页数
	Records int           // 数据总数
	Size    int           // 单页数量
}
