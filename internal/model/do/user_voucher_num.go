package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// UserVoucherNum is the golang structure of table shop_user_voucher_num for DAO operations like Where/Data.
type UserVoucherNum struct {
	g.Meta     `orm:"table:shop_user_voucher_num, do:true"`
	UvnId      interface{} // 领取编号
	ActivityId interface{} // 活动编号
	UserId     interface{} // 所属用户
	UvnNum     interface{} // 领取数量
	Version    interface{} // 乐观锁
}

type UserVoucherNumListInput struct {
	ml.BaseList
	Where UserVoucherNum // 查询条件
}

type UserVoucherNumListOutput struct {
	Items   []*entity.UserVoucherNum // 列表
	Page    int                      // 分页号码
	Total   int                      // 总页数
	Records int                      // 数据总数
	Size    int                      // 单页数量
}

type UserVoucherNumListKeyOutput struct {
	Items   []interface{} // 列表
	Page    int           // 分页号码
	Total   int           // 总页数
	Records int           // 数据总数
	Size    int           // 单页数量
}
