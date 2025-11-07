package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// PageCategoryNav is the golang structure of table sys_page_category_nav for DAO operations like Where/Data.
type PageCategoryNav struct {
	g.Meta            `orm:"table:sys_page_category_nav, do:true"`
	CategoryNavId     interface{} // 编号
	CategoryNavName   interface{} // 分类名称
	CategoryNavImage  interface{} // 分类图片
	CategoryIds       interface{} // 推荐分类(DOT)
	ItemIds           interface{} // 推荐商品(DOT)
	BrandIds          interface{} // 推荐品牌(DOT)
	CategoryNavAdv    interface{} // 广告数据(JSON)
	CategoryNavType   interface{} // 模板分类(ENUM):1-分类模板1;2-商品模板
	CategoryNavOrder  interface{} // 排序
	CategoryNavEnable interface{} // 是否启用(BOOL):0-不显示;1-显示
}

type PageCategoryNavListInput struct {
	ml.BaseList
	Where PageCategoryNav // 查询条件
}

type PageCategoryNavListOutput struct {
	Items   []*entity.PageCategoryNav // 列表
	Page    int                       // 分页号码
	Total   int                       // 总页数
	Records int                       // 数据总数
	Size    int                       // 单页数量
}

type PageCategoryNavListKeyOutput struct {
	Items   []interface{} // 列表
	Page    int           // 分页号码
	Total   int           // 总页数
	Records int           // 数据总数
	Size    int           // 单页数量
}
