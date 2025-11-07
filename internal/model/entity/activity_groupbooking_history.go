package entity

// ActivityGroupbookingHistory is the golang structure for table activity_groupbooking_history.
type ActivityGroupbookingHistory struct {
	GbhId      uint   `json:"gbh_id"      ` // 拼团记录编号
	UserId     uint   `json:"user_id"     ` // 用户编号
	ActivityId uint   `json:"activity_id" ` // 团购活动编号
	GbhTime    int64  `json:"gbh_time"    ` // 参加团购时间
	OrderId    string `json:"order_id"    ` // 拼团订单
	GbId       uint   `json:"gb_id"       ` // 参团的编号
	GbhFlag    uint   `json:"gbh_flag"    ` // 是否支付(BOOL):0-未支付;1-已支付
	GbEnable   uint   `json:"gb_enable"   ` // 拼团状态(ENUM):1-成功;2-进程中;0-失败;3-未生效
}
