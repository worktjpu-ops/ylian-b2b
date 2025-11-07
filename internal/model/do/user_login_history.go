package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// UserLoginHistory is the golang structure of table account_user_login_history for DAO operations like Where/Data.
type UserLoginHistory struct {
	g.Meta             `orm:"table:account_user_login_history, do:true"`
	UserLoginHistoryId interface{} // 日志编号
	UserId             interface{} // 用户编号
	UserAccount        interface{} // 用户账号
	UserLoginIp        interface{} // 登录IP
	UserLoginTime      interface{} // 登录时间
	UserLoginState     interface{} // 登录状态(BOOL):0-登录失败;1-登录成功
}

type UserLoginHistoryListInput struct {
	ml.BaseList
	Where UserLoginHistory // 查询条件
}

type UserLoginHistoryListOutput struct {
	Items   []*entity.UserLoginHistory // 列表
	Page    int                        // 分页号码
	Total   int                        // 总页数
	Records int                        // 数据总数
	Size    int                        // 单页数量
}

type UserLoginHistoryListKeyOutput struct {
	Items   []interface{} // 列表
	Page    int           // 分页号码
	Total   int           // 总页数
	Records int           // 数据总数
	Size    int           // 单页数量
}
