package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// FeedbackBase is the golang structure for table feedback_base.
type FeedbackBase struct {
	FeedbackId                 uint        `json:"feedback_id"                   ` // 反馈编号
	FeedbackCategoryId         uint        `json:"feedback_category_id"          ` // 分类编号
	UserId                     uint        `json:"user_id"                       ` // 用户编号
	UserNickname               string      `json:"user_nickname"                 ` // 用户昵称
	FeedbackQuestion           string      `json:"feedback_question"             ` // 反馈问题:在这里描述您遇到的问题
	FeedbackQuestionUrl        string      `json:"feedback_question_url"         ` // 页面链接
	FeedbackQuestionAnswer     string      `json:"feedback_question_answer"      ` // 反馈问题
	FeedbackQuestionTime       *gtime.Time `json:"feedback_question_time"        ` // 反馈时间
	FeedbackQuestionAnswerTime *gtime.Time `json:"feedback_question_answer_time" ` // 回复时间
	FeedbackQuestionStatus     bool        `json:"feedback_question_status"      ` // 举报状态(BOOL):0-未处理;1-已处理
	FeedbackQuestionResult     uint        `json:"feedback_question_result"      ` // 举报处理结果(ENUM):1-无效举报;2-恶意举报;3-有效举报
	ItemId                     uint64      `json:"item_id"                       ` // 产品编号
	AdminId                    uint        `json:"admin_id"                      ` // 回复人员
}
