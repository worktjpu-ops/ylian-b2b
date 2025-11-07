package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// ArticleCategory is the golang structure of table cms_article_category for DAO operations like Where/Data.
type ArticleCategory struct {
	g.Meta           `orm:"table:cms_article_category, do:true"`
	CategoryId       interface{} // 分类编号
	CategoryName     interface{} // 分类名称
	CategoryParentId interface{} // 上级编号
	CategoryImageUrl interface{} // 分类图标
	CategoryKeywords interface{} // 分类关键词
	CategoryDesc     interface{} // 分类描述
	CategoryCount    interface{} // 内容数量
	CategoryTemplate interface{} // 分类模板
	CategoryAlias    interface{} // 分类别名
	CategoryOrder    interface{} // 分类排序
	CategoryBuildin  interface{} // 系统内置(BOOL):0-非内置;1-内置;
	CategoryIsLeaf   interface{} // 叶节点(BOOL):0-否;1-是;
}

type ArticleCategoryListInput struct {
	ml.BaseList
	Where ArticleCategory // 查询条件
}

type ArticleCategoryListOutput struct {
	Items   []*entity.ArticleCategory // 列表
	Page    int                       // 分页号码
	Total   int                       // 总页数
	Records int                       // 数据总数
	Size    int                       // 单页数量
}

type ArticleCategoryListKeyOutput struct {
	Items   []interface{} // 列表
	Page    int           // 分页号码
	Total   int           // 总页数
	Records int           // 数据总数
	Size    int           // 单页数量
}
