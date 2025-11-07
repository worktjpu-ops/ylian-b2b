package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// ArticleComment is the golang structure for table article_comment.
type ArticleComment struct {
	CommentId         uint64      `json:"comment_id"          ` // 评论编号
	ArticleId         uint64      `json:"article_id"          ` // 文章编号
	CommentUserIp     string      `json:"comment_user_ip"     ` // 评论IP
	CommentTime       *gtime.Time `json:"comment_time"        ` // 评论时间
	CommentContent    string      `json:"comment_content"     ` // 评论内容
	CommentKarma      uint        `json:"comment_karma"       ` // 评论karma值
	CommentApproved   string      `json:"comment_approved"    ` // 评论许可(ENUM):0-0;1-1;spam-spam'
	CommentAgent      string      `json:"comment_agent"       ` // 评论代理:（浏览器，操作系统等）
	CommentType       string      `json:"comment_type"        ` // 评论类型:（pingback|trackback)
	CommentParentId   uint64      `json:"comment_parent_id"   ` // 上级编号
	UserId            uint        `json:"user_id"             ` // 评论者编号
	CommentHelpfulNum uint        `json:"comment_helpful_num" ` // 有帮助数
	CommentIsShow     bool        `json:"comment_is_show"     ` // 是否显示(BOOL):1-显示;0-不显示
}
