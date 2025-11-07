package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// ArticleTag is the golang structure of table cms_article_tag for DAO operations like Where/Data.
type ArticleTag struct {
	g.Meta   `orm:"table:cms_article_tag, do:true"`
	TagId    interface{} // 标签编号
	TagName  interface{} // 标签名称
	TagCount interface{} // 内容数量
	UserId   interface{} // 用户编号
	Version  interface{} // 版本
}

type ArticleTagListInput struct {
	ml.BaseList
	Where ArticleTag // 查询条件
}

type ArticleTagListOutput struct {
	Items   []*entity.ArticleTag // 列表
	Page    int                  // 分页号码
	Total   int                  // 总页数
	Records int                  // 数据总数
	Size    int                  // 单页数量
}

type ArticleTagListKeyOutput struct {
	Items   []interface{} // 列表
	Page    int           // 分页号码
	Total   int           // 总页数
	Records int           // 数据总数
	Size    int           // 单页数量
}
