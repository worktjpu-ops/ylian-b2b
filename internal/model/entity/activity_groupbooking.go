package entity

// ActivityGroupbooking is the golang structure for table activity_groupbooking.
type ActivityGroupbooking struct {
	GbId             uint  `json:"gb_id"              ` // 拼团编号
	UserId           uint  `json:"user_id"            ` // 创建团用户编号
	ActivityId       uint  `json:"activity_id"        ` // 拼团活动编号
	GbDatetime       int64 `json:"gb_datetime"        ` // 开团时间
	GbEndtime        int64 `json:"gb_endtime"         ` // 结算时间
	GbEnable         uint  `json:"gb_enable"          ` // 拼团状态(ENUM):1-成功;2-进程中;0-失败;3-未生效
	GbAmountQuantity uint  `json:"gb_amount_quantity" ` // 参与人数
	GbQuantity       uint  `json:"gb_quantity"        ` // 成团有效数量
	Version          uint  `json:"version"            ` // 版本
}
