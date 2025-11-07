package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// UserAdmin is the golang structure of table admin_user_admin for DAO operations like Where/Data.
type UserAdmin struct {
	g.Meta           `orm:"table:admin_user_admin, do:true"`
	UserId           interface{} // 用户编号
	UserRoleId       interface{} // 权限角色
	UserAdminCtime   *gtime.Time // 创建时间
	UserAdminUtime   *gtime.Time // 更新时间
	UserIsSuperadmin interface{} // 是否超管
}

type UserAdminListInput struct {
	ml.BaseList
	Where UserAdmin // 查询条件
}

type UserAdminListOutput struct {
	Items   []*entity.UserAdmin // 列表
	Page    int                 // 分页号码
	Total   int                 // 总页数
	Records int                 // 数据总数
	Size    int                 // 单页数量
}

type UserAdminListKeyOutput struct {
	Items   []interface{} // 列表
	Page    int           // 分页号码
	Total   int           // 总页数
	Records int           // 数据总数
	Size    int           // 单页数量
}
