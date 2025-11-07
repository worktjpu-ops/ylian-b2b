package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// ProductTag is the golang structure of table pt_product_tag for DAO operations like Where/Data.
type ProductTag struct {
	g.Meta    `orm:"table:pt_product_tag, do:true"`
	Id        interface{} // 标签编号
	StoreId   interface{} // 店铺编号
	TagName   interface{} // 标签名称
	TagSort   interface{} // 排序
	Enable    interface{} // 是否启用
	BuildIn   interface{} // 是否内置
	CreatedAt *gtime.Time //
	UpdatedAt *gtime.Time //
}

type ProductTagListInput struct {
	ml.BaseList
	Where ProductTag // 查询条件
}

type ProductTagListOutput struct {
	Items   []*entity.ProductTag // 列表
	Page    int                  // 分页号码
	Total   int                  // 总页数
	Records int                  // 数据总数
	Size    int                  // 单页数量
}
