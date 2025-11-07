package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// UserBase is the golang structure of table account_user_base for DAO operations like Where/Data.
type UserBase struct {
	g.Meta       `orm:"table:account_user_base, do:true"`
	UserId       interface{} // 用户编号
	UserAccount  interface{} // 用户账号
	UserPassword interface{} // 用户密码
	UserSalt     interface{} // salt值
	DeletedAt    *gtime.Time // 是否删除：0 未删除；1 删除
	UserType     interface{} // 用户类型
}

type UserBaseListInput struct {
	ml.BaseList
	Where UserBase // 查询条件
}

type UserBaseListOutput struct {
	Items   []*entity.UserBase // 列表
	Page    int                // 分页号码
	Total   int                // 总页数
	Records int                // 数据总数
	Size    int                // 单页数量
}

type UserBaseListKeyOutput struct {
	Items   []interface{} // 列表
	Page    int           // 分页号码
	Total   int           // 总页数
	Records int           // 数据总数
	Size    int           // 单页数量
}
