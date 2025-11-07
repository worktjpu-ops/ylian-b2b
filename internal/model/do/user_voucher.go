package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"
)

// UserVoucher is the golang structure of table shop_user_voucher for DAO operations like Where/Data.
type UserVoucher struct {
	g.Meta                `orm:"table:shop_user_voucher, do:true"`
	UserVoucherId         interface{} // 代金券编号
	ActivityId            interface{} // 代金券模版编号
	ActivityName          interface{} // 代金券名称
	VoucherStateId        interface{} // 代金券状态(ENUM):1501-未用;1502-已用;1503-过期;1504-收回
	UserVoucherTime       *gtime.Time // 代金券发放日期
	UserId                interface{} // 所属用户
	OrderId               interface{} // 订单编号
	UserVoucherActivetime *gtime.Time // 使用时间
	VoucherPrice          interface{} // 优惠券可抵扣价格
	VoucherSubtotal       interface{} // 使用优惠券的订单金额
	VoucherStartDate      interface{} // 生效时间
	VoucherEndDate        interface{} // 失效时间
	StoreId               interface{} // 所属店铺编号
	ItemId                interface{} // 单品优惠商品编号(DOT)
	VoucherType           interface{} // 优惠券类型(ENUM): 0-普通优惠券;1-免拼券
	WriteoffCode          interface{} // 线下活动提货码
	ActivityRule          interface{} // 活动规则(JSON):不检索{rule_id:{}, rule_id:{}},统一解析规则{"requirement":{"buy":{"item":[1,2,3],"subtotal":"通过计算修正满足的条件"}},"rule":[{"total":100,"max_num":1,"item":{"1":1,"1200":3}},{"total":200,"max_num":1,"item":{"1":1,"1200":3}}]}
}

type UserVoucherListInput struct {
	ml.BaseList
	Where UserVoucher // 查询条件
}

type UserVoucherListOutput struct {
	Items   []*entity.UserVoucher // 列表
	Page    int                   // 分页号码
	Total   int                   // 总页数
	Records int                   // 数据总数
	Size    int                   // 单页数量
}

type UserVoucherListKeyOutput struct {
	Items   []interface{} // 列表
	Page    int           // 分页号码
	Total   int           // 总页数
	Records int           // 数据总数
	Size    int           // 单页数量
}
