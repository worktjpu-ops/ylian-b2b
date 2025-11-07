package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// FeedbackBase is the golang structure of table sys_feedback_base for DAO operations like Where/Data.
type FeedbackBase struct {
	g.Meta                     `orm:"table:sys_feedback_base, do:true"`
	FeedbackId                 interface{} // 反馈编号
	FeedbackCategoryId         interface{} // 分类编号
	UserId                     interface{} // 用户编号
	UserNickname               interface{} // 用户昵称
	FeedbackQuestion           interface{} // 反馈问题:在这里描述您遇到的问题
	FeedbackQuestionUrl        interface{} // 页面链接
	FeedbackQuestionAnswer     interface{} // 反馈问题
	FeedbackQuestionTime       *gtime.Time // 反馈时间
	FeedbackQuestionAnswerTime *gtime.Time // 回复时间
	FeedbackQuestionStatus     interface{} // 举报状态(BOOL):0-未处理;1-已处理
	FeedbackQuestionResult     interface{} // 举报处理结果(ENUM):1-无效举报;2-恶意举报;3-有效举报
	ItemId                     interface{} // 产品编号
	AdminId                    interface{} // 回复人员
}

type FeedbackBaseListInput struct {
	ml.BaseList
	Where FeedbackBase // 查询条件
}

type FeedbackBaseListOutput struct {
	Items   []*entity.FeedbackBase // 列表
	Page    int                    // 分页号码
	Total   int                    // 总页数
	Records int                    // 数据总数
	Size    int                    // 单页数量
}

type FeedbackBaseListKeyOutput struct {
	Items   []interface{} // 列表
	Page    int           // 分页号码
	Total   int           // 总页数
	Records int           // 数据总数
	Size    int           // 单页数量
}
