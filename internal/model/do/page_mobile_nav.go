package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// PageMobileNav is the golang structure of table sys_page_mobile_nav for DAO operations like Where/Data.
type PageMobileNav struct {
	g.Meta        `orm:"table:sys_page_mobile_nav, do:true"`
	CategoryId    interface{} // 商品类别编号-一级分类使用
	CategoryName  interface{} // 分类名称
	CategoryAlias interface{} // 分类别名
	CategoryImage interface{} // 分类图片
	PageId        interface{} // 页面编号
	CategoryOrder interface{} // 排序
	SubsiteId     interface{} // 分站id
}

type PageMobileNavListInput struct {
	ml.BaseList
	Where PageMobileNav // 查询条件
}

type PageMobileNavListOutput struct {
	Items   []*entity.PageMobileNav // 列表
	Page    int                     // 分页号码
	Total   int                     // 总页数
	Records int                     // 数据总数
	Size    int                     // 单页数量
}

type PageMobileNavListKeyOutput struct {
	Items   []interface{} // 列表
	Page    int           // 分页号码
	Total   int           // 总页数
	Records int           // 数据总数
	Size    int           // 单页数量
}
