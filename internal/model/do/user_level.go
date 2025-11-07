package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// UserLevel is the golang structure of table account_user_level for DAO operations like Where/Data.
type UserLevel struct {
	g.Meta             `orm:"table:account_user_level, do:true"`
	UserLevelId        interface{} // 等级编号
	UserLevelName      interface{} // 等级名称
	UserLevelExp       interface{} // 升级经验值
	UserLevelSpend     interface{} // 累计消费
	UserLevelLogo      interface{} // 等级图标
	UserLevelRate      interface{} // 折扣率百分比
	UserLevelTime      interface{} // 修改时间
	UserLevelIsBuildin interface{} // 系统内置(BOOL):0-否;1-是
}

type UserLevelListInput struct {
	ml.BaseList
	Where UserLevel // 查询条件
}

type UserLevelListOutput struct {
	Items   []*entity.UserLevel // 列表
	Page    int                 // 分页号码
	Total   int                 // 总页数
	Records int                 // 数据总数
	Size    int                 // 单页数量
}

type UserLevelListKeyOutput struct {
	Items   []interface{} // 列表
	Page    int           // 分页号码
	Total   int           // 总页数
	Records int           // 数据总数
	Size    int           // 单页数量
}
