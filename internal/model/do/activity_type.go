package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// ActivityType is the golang structure of table marketing_activity_type for DAO operations like Where/Data.
type ActivityType struct {
	g.Meta                `orm:"table:marketing_activity_type, do:true"`
	ActivityTypeId        interface{} // 类型编号
	ActivityTypeName      interface{} // 类型名称
	ActivityTypeTitle     interface{} // 类型标题
	ActivityTypeIcon      interface{} // 类型图标
	ActivityTypeIntroduce interface{} // 活动介绍
	ActivityTypePrize     interface{} // 活动奖励(JSON):待扩展
	ActivityTypeSort      interface{} // 活动排序
	ActivityTypeEnable    interface{} // 是否启用(BOOL):0-不启用;1-启用
}

type ActivityTypeListInput struct {
	ml.BaseList
	Where ActivityType // 查询条件
}

type ActivityTypeListOutput struct {
	Items   []*entity.ActivityType // 列表
	Page    int                    // 分页号码
	Total   int                    // 总页数
	Records int                    // 数据总数
	Size    int                    // 单页数量
}

type ActivityTypeListKeyOutput struct {
	Items   []interface{} // 列表
	Page    int           // 分页号码
	Total   int           // 总页数
	Records int           // 数据总数
	Size    int           // 单页数量
}
