package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// ArticleComment is the golang structure of table cms_article_comment for DAO operations like Where/Data.
type ArticleComment struct {
	g.Meta            `orm:"table:cms_article_comment, do:true"`
	CommentId         interface{} // 评论编号
	ArticleId         interface{} // 文章编号
	CommentUserIp     interface{} // 评论IP
	CommentTime       *gtime.Time // 评论时间
	CommentContent    interface{} // 评论内容
	CommentKarma      interface{} // 评论karma值
	CommentApproved   interface{} // 评论许可(ENUM):0-0;1-1;spam-spam'
	CommentAgent      interface{} // 评论代理:（浏览器，操作系统等）
	CommentType       interface{} // 评论类型:（pingback|trackback)
	CommentParentId   interface{} // 上级编号
	UserId            interface{} // 评论者编号
	CommentHelpfulNum interface{} // 有帮助数
	CommentIsShow     interface{} // 是否显示(BOOL):1-显示;0-不显示
}

type ArticleCommentListInput struct {
	ml.BaseList
	Where ArticleComment // 查询条件
}

type ArticleCommentListOutput struct {
	Items   []*entity.ArticleComment // 列表
	Page    int                      // 分页号码
	Total   int                      // 总页数
	Records int                      // 数据总数
	Size    int                      // 单页数量
}

type ArticleCommentListKeyOutput struct {
	Items   []interface{} // 列表
	Page    int           // 分页号码
	Total   int           // 总页数
	Records int           // 数据总数
	Size    int           // 单页数量
}
