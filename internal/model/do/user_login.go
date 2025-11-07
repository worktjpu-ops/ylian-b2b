package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// UserLogin is the golang structure of table account_user_login for DAO operations like Where/Data.
type UserLogin struct {
	g.Meta            `orm:"table:account_user_login, do:true"`
	UserId            interface{} // 用户编号
	UserActiveTime    interface{} // 激活时间
	UserRegIp         interface{} // 注册IP
	UserRegDate       *gtime.Time // 注册日期
	UserRegTime       interface{} // 注册时间
	UserCountLogin    interface{} // 登录次数
	UserLastloginIp   interface{} // 上次登录IP
	UserLastloginTime interface{} // 上次登录时间
	UserClientid      interface{} // APPCID(DOT)
}

type UserLoginListInput struct {
	ml.BaseList
	Where UserLogin // 查询条件
}

type UserLoginListOutput struct {
	Items   []*entity.UserLogin // 列表
	Page    int                 // 分页号码
	Total   int                 // 总页数
	Records int                 // 数据总数
	Size    int                 // 单页数量
}

type UserLoginListKeyOutput struct {
	Items   []interface{} // 列表
	Page    int           // 分页号码
	Total   int           // 总页数
	Records int           // 数据总数
	Size    int           // 单页数量
}
