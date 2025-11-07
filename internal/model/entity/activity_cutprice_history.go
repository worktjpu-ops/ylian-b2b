package entity

// ActivityCutpriceHistory is the golang structure for table activity_cutprice_history.
type ActivityCutpriceHistory struct {
	AchId       uint    `json:"ach_id"       ` // 砍价历史编号
	ActivityId  uint    `json:"activity_id"  ` // 活动编号
	UserId      uint    `json:"user_id"      ` // 砍价用户
	AchPrice    float64 `json:"ach_price"    ` // 砍掉价格
	AchDatetime uint64  `json:"ach_datetime" ` // 砍价时间
	AcId        uint    `json:"ac_id"        ` // 砍价编号
}
