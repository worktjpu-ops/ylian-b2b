package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// UserTagGroup is the golang structure of table account_user_tag_group for DAO operations like Where/Data.
type UserTagGroup struct {
	g.Meta          `orm:"table:account_user_tag_group, do:true"`
	TagGroupId      interface{} // 分组编号
	TagGroupName    interface{} // 分组名称
	TagGroupSort    interface{} // 分组排序:从小到大
	TagGroupEnable  interface{} // 是否有效(BOOL):0-禁用;1-启用
	TagGroupBuildin interface{} // 系统内置(BOOL):1-是; 0-否
	UpdateTime      *gtime.Time // 更新时间
	CreateTime      *gtime.Time // 添加时间
}

type UserTagGroupListInput struct {
	ml.BaseList
	Where UserTagGroup // 查询条件
}

type UserTagGroupListOutput struct {
	Items   []*entity.UserTagGroup // 列表
	Page    int                    // 分页号码
	Total   int                    // 总页数
	Records int                    // 数据总数
	Size    int                    // 单页数量
}

type UserTagGroupListKeyOutput struct {
	Items   []interface{} // 列表
	Page    int           // 分页号码
	Total   int           // 总页数
	Records int           // 数据总数
	Size    int           // 单页数量
}
