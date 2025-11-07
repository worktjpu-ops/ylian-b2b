package entity

// DistributionGeneratedCommission is the golang structure for table distribution_generated_commission.
type DistributionGeneratedCommission struct {
	UgcId        string  `json:"ugc_id"         ` // 贡献佣金编号:user_id + '-' + level
	UserId       uint    `json:"user_id"        ` // 推广粉丝
	UserParentId uint    `json:"user_parent_id" ` // 上级推广员编号
	UgcLevel     uint    `json:"ugc_level"      ` // 推广层级: 1父  ,2祖父, 记录不变，如果关系更变，则增加其它记录
	UgcAmount    float64 `json:"ugc_amount"     ` // 产生佣金
	UgcNum       uint    `json:"ugc_num"        ` // 订单数量
	UserTime     uint64  `json:"user_time"      ` // 注册时间
}
