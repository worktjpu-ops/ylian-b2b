package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// UserExpHistory is the golang structure for table user_exp_history.
type UserExpHistory struct {
	ExpLogId    uint        `json:"exp_log_id"    ` //
	ExpKindId   uint        `json:"exp_kind_id"   ` // 类型(ENUM):1-获取;2-消耗
	ExpTypeId   uint        `json:"exp_type_id"   ` // 积分类型(ENUM):1-会员注册;2-会员登录;3-商品评论;4-购买商品;5-管理员操作;7-积分换购商品;8-积分兑换代金券
	UserId      uint        `json:"user_id"       ` // 会员编号
	ExpLogValue uint        `json:"exp_log_value" ` // 可用经验
	UserExp     uint        `json:"user_exp"      ` // 当前经验
	ExpLogTime  *gtime.Time `json:"exp_log_time"  ` // 创建时间
	ExpLogDesc  string      `json:"exp_log_desc"  ` // 描述
	StoreId     uint        `json:"store_id"      ` // 所属店铺
	ExpLogDate  *gtime.Time `json:"exp_log_date"  ` // 获得经验的日期
}
