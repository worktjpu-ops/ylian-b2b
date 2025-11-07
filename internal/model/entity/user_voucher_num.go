package entity

// UserVoucherNum is the golang structure for table user_voucher_num.
type UserVoucherNum struct {
	UvnId      int  `json:"uvn_id"      ` // 领取编号
	ActivityId uint `json:"activity_id" ` // 活动编号
	UserId     uint `json:"user_id"     ` // 所属用户
	UvnNum     uint `json:"uvn_num"     ` // 领取数量
	Version    uint `json:"version"     ` // 乐观锁
}
