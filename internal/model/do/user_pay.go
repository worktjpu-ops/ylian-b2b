package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// UserPay is the golang structure of table pay_user_pay for DAO operations like Where/Data.
type UserPay struct {
	g.Meta        `orm:"table:pay_user_pay, do:true"`
	UserId        interface{} // 用户编号
	UserPayPasswd interface{} // 支付确认密码
	UserPaySalt   interface{} // salt
}

type UserPayListInput struct {
	ml.BaseList
	Where UserPay // 查询条件
}

type UserPayListOutput struct {
	Items   []*entity.UserPay // 列表
	Page    int               // 分页号码
	Total   int               // 总页数
	Records int               // 数据总数
	Size    int               // 单页数量
}

type UserPayListKeyOutput struct {
	Items   []interface{} // 列表
	Page    int           // 分页号码
	Total   int           // 总页数
	Records int           // 数据总数
	Size    int           // 单页数量
}
