package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// FeedbackCategory is the golang structure of table sys_feedback_category for DAO operations like Where/Data.
type FeedbackCategory struct {
	g.Meta                 `orm:"table:sys_feedback_category, do:true"`
	FeedbackCategoryId     interface{} // 分类编号
	FeedbackCategoryName   interface{} // 分类名称
	FeedbackTypeId         interface{} // 反馈类型
	FeedbackCategoryEnable interface{} // 是否启用(BOOL):0-禁用;1-启用
}

type FeedbackCategoryListInput struct {
	ml.BaseList
	Where FeedbackCategory // 查询条件
}

type FeedbackCategoryListOutput struct {
	Items   []*entity.FeedbackCategory // 列表
	Page    int                        // 分页号码
	Total   int                        // 总页数
	Records int                        // 数据总数
	Size    int                        // 单页数量
}

type FeedbackCategoryListKeyOutput struct {
	Items   []interface{} // 列表
	Page    int           // 分页号码
	Total   int           // 总页数
	Records int           // 数据总数
	Size    int           // 单页数量
}
