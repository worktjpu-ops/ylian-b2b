package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// ProductType is the golang structure of table pt_product_type for DAO operations like Where/Data.
type ProductType struct {
	g.Meta      `orm:"table:pt_product_type, do:true"`
	TypeId      interface{} // 编号
	TypeName    interface{} // 类型名称
	TypeRemark  interface{} // 备注
	CategoryId  interface{} // 分类编号-快捷定位功能
	SpecIds     interface{} // 规格编号(DOT)
	BrandIds    interface{} // 品牌编号(DOT)
	AssistIds   interface{} // 辅助属性(DOT)
	TypeIsDraft interface{} // 是否草稿(ENUM):1-草稿;0-发布
	TypeBuildin interface{} // 系统内置(BOOL):1-内置; 0-非内置
}

type ProductTypeListInput struct {
	ml.BaseList
	Where ProductType // 查询条件
}

type ProductTypeListOutput struct {
	Items   []*entity.ProductType // 列表
	Page    int                   // 分页号码
	Total   int                   // 总页数
	Records int                   // 数据总数
	Size    int                   // 单页数量
}

type ProductTypeListKeyOutput struct {
	Items   []interface{} // 列表
	Page    int           // 分页号码
	Total   int           // 总页数
	Records int           // 数据总数
	Size    int           // 单页数量
}
