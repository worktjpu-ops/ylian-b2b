package entity

// ActivityCutprice is the golang structure for table activity_cutprice.
type ActivityCutprice struct {
	AcId            uint    `json:"ac_id"              ` // 砍价编号
	ActivityId      uint    `json:"activity_id"        ` // 砍价商品编号
	UserId          uint    `json:"user_id"            ` // 用户编号
	AcSalePrice     float64 `json:"ac_sale_price"      ` // 砍价后价格
	AcDatetime      uint64  `json:"ac_datetime"        ` // 创建时间
	OrderId         string  `json:"order_id"           ` // 订单号
	AcMixLimitPrice float64 `json:"ac_mix_limit_price" ` // 砍价底价
	AcNum           uint    `json:"ac_num"             ` // 砍价人数
	Version         uint    `json:"version"            ` // 版本
}
