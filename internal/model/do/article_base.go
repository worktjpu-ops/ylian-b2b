package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// ArticleBase is the golang structure of table cms_article_base for DAO operations like Where/Data.
type ArticleBase struct {
	g.Meta                `orm:"table:cms_article_base, do:true"`
	ArticleId             interface{} // 文章编号
	ArticleTitle          interface{} // 文章标题
	ArticleName           interface{} // 文章别名
	ArticleExcerpt        interface{} // 文章摘要
	ArticleContent        interface{} // 文章内容(HTML)
	ArticleUrl            interface{} // 调用网址:默认为本页面构造的网址
	CategoryId            interface{} // 所属分类
	ArticleTemplate       interface{} // 文章模板
	ArticleSeoTitle       interface{} // SEO标题
	ArticleSeoKeywords    interface{} // SEO关键字
	ArticleSeoDescription interface{} // SEO描述
	ArticleReplyFlag      interface{} // 启用问答(BOOL):0-否;1-是
	ArticleLang           interface{} // 文章语言
	ArticleType           interface{} // 文章类型(ENUM):1-文章;2-公告
	ArticleSort           interface{} // 文章排序
	ArticleStatus         interface{} // 文章状态(BOOL):0-关闭;1-启用
	ArticleAddTime        *gtime.Time // 添加时间
	ArticleImage          interface{} // 文章图片
	UserId                interface{} // 文章作者
	ArticleTags           interface{} // 文章标签(DOT):文章标签
	ArticleIsPopular      interface{} // 是否热门(BOOL):0-否;1-是
}

type ArticleBaseListInput struct {
	ml.BaseList
	Where ArticleBase // 查询条件
}

type ArticleBaseListOutput struct {
	Items   []*entity.ArticleBase // 列表
	Page    int                   // 分页号码
	Total   int                   // 总页数
	Records int                   // 数据总数
	Size    int                   // 单页数量
}

type ArticleBaseListKeyOutput struct {
	Items   []interface{} // 列表
	Page    int           // 分页号码
	Total   int           // 总页数
	Records int           // 数据总数
	Size    int           // 单页数量
}
