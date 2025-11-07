package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// ArticleBase is the golang structure for table article_base.
type ArticleBase struct {
	ArticleId             int         `json:"article_id"              ` // 文章编号
	ArticleTitle          string      `json:"article_title"           ` // 文章标题
	ArticleName           string      `json:"article_name"            ` // 文章别名
	ArticleExcerpt        string      `json:"article_excerpt"         ` // 文章摘要
	ArticleContent        string      `json:"article_content"         ` // 文章内容(HTML)
	ArticleUrl            string      `json:"article_url"             ` // 调用网址:默认为本页面构造的网址
	CategoryId            uint        `json:"category_id"             ` // 所属分类
	ArticleTemplate       string      `json:"article_template"        ` // 文章模板
	ArticleSeoTitle       string      `json:"article_seo_title"       ` // SEO标题
	ArticleSeoKeywords    string      `json:"article_seo_keywords"    ` // SEO关键字
	ArticleSeoDescription string      `json:"article_seo_description" ` // SEO描述
	ArticleReplyFlag      bool        `json:"article_reply_flag"      ` // 启用问答(BOOL):0-否;1-是
	ArticleLang           string      `json:"article_lang"            ` // 文章语言
	ArticleType           uint        `json:"article_type"            ` // 文章类型(ENUM):1-文章;2-公告
	ArticleSort           uint        `json:"article_sort"            ` // 文章排序
	ArticleStatus         bool        `json:"article_status"          ` // 文章状态(BOOL):0-关闭;1-启用
	ArticleAddTime        *gtime.Time `json:"article_add_time"        ` // 添加时间
	ArticleImage          string      `json:"article_image"           ` // 文章图片
	UserId                uint        `json:"user_id"                 ` // 文章作者
	ArticleTags           string      `json:"article_tags"            ` // 文章标签(DOT):文章标签
	ArticleIsPopular      bool        `json:"article_is_popular"      ` // 是否热门(BOOL):0-否;1-是
}
