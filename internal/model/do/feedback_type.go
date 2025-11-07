package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// FeedbackType is the golang structure of table sys_feedback_type for DAO operations like Where/Data.
type FeedbackType struct {
	g.Meta             `orm:"table:sys_feedback_type, do:true"`
	FeedbackTypeId     interface{} // 类型编号
	FeedbackTypeName   interface{} // 类型名称
	FeedbackTypeEnable interface{} // 是否启用(BOOL):0-禁用;1-启用
	FeedbackTypeGenus  interface{} // 所属身份(ENUM):1-会员所属;2-经销商所属
}

type FeedbackTypeListInput struct {
	ml.BaseList
	Where FeedbackType // 查询条件
}

type FeedbackTypeListOutput struct {
	Items   []*entity.FeedbackType // 列表
	Page    int                    // 分页号码
	Total   int                    // 总页数
	Records int                    // 数据总数
	Size    int                    // 单页数量
}

type FeedbackTypeListKeyOutput struct {
	Items   []interface{} // 列表
	Page    int           // 分页号码
	Total   int           // 总页数
	Records int           // 数据总数
	Size    int           // 单页数量
}
