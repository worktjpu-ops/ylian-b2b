package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// UserVoucher is the golang structure for table user_voucher.
type UserVoucher struct {
	UserVoucherId         uint        `json:"user_voucher_id"         ` // 代金券编号
	ActivityId            uint        `json:"activity_id"             ` // 代金券模版编号
	ActivityName          string      `json:"activity_name"           ` // 代金券名称
	VoucherStateId        uint        `json:"voucher_state_id"        ` // 代金券状态(ENUM):1501-未用;1502-已用;1503-过期;1504-收回
	UserVoucherTime       *gtime.Time `json:"user_voucher_time"       ` // 代金券发放日期
	UserId                uint        `json:"user_id"                 ` // 所属用户
	OrderId               string      `json:"order_id"                ` // 订单编号
	UserVoucherActivetime *gtime.Time `json:"user_voucher_activetime" ` // 使用时间
	VoucherPrice          float64     `json:"voucher_price"           ` // 优惠券可抵扣价格
	VoucherSubtotal       float64     `json:"voucher_subtotal"        ` // 使用优惠券的订单金额
	VoucherStartDate      int64       `json:"voucher_start_date"      ` // 生效时间
	VoucherEndDate        int64       `json:"voucher_end_date"        ` // 失效时间
	StoreId               uint        `json:"store_id"                ` // 所属店铺编号
	ItemId                string      `json:"item_id"                 ` // 单品优惠商品编号(DOT)
	VoucherType           uint        `json:"voucher_type"            ` // 优惠券类型(ENUM): 0-普通优惠券;1-免拼券
	WriteoffCode          string      `json:"writeoff_code"           ` // 线下活动提货码
	ActivityRule          string      `json:"activity_rule"           ` // 活动规则(JSON):不检索{rule_id:{}, rule_id:{}},统一解析规则{"requirement":{"buy":{"item":[1,2,3],"subtotal":"通过计算修正满足的条件"}},"rule":[{"total":100,"max_num":1,"item":{"1":1,"1200":3}},{"total":200,"max_num":1,"item":{"1":1,"1200":3}}]}
}
