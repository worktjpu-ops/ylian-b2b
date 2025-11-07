package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// UserRole is the golang structure of table admin_user_role for DAO operations like Where/Data.
type UserRole struct {
	g.Meta          `orm:"table:admin_user_role, do:true"`
	UserRoleId      interface{} // 角色编号
	UserRoleName    interface{} // 角色名称
	UserRoleCode    interface{} // 角色标识
	MenuIds         interface{} // 请求列表(DOT)
	UserRoleCtime   *gtime.Time // 创建时间
	UserRoleUtime   *gtime.Time // 更新时间
	UserRoleBuildin interface{} // 系统内置(BOOL):1-是; 0-否
}

type UserRoleListInput struct {
	ml.BaseList
	Where UserRole // 查询条件
}

type UserRoleListOutput struct {
	Items   []*entity.UserRole // 列表
	Page    int                // 分页号码
	Total   int                // 总页数
	Records int                // 数据总数
	Size    int                // 单页数量
}

type UserRoleListKeyOutput struct {
	Items   []interface{} // 列表
	Page    int           // 分页号码
	Total   int           // 总页数
	Records int           // 数据总数
	Size    int           // 单页数量
}
