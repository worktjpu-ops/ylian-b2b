package entity

// UserLevel is the golang structure for table user_level.
type UserLevel struct {
	UserLevelId        uint   `json:"user_level_id"         ` // 等级编号
	UserLevelName      string `json:"user_level_name"       ` // 等级名称
	UserLevelExp       uint   `json:"user_level_exp"        ` // 升级经验值
	UserLevelSpend     uint   `json:"user_level_spend"      ` // 累计消费
	UserLevelLogo      string `json:"user_level_logo"       ` // 等级图标
	UserLevelRate      uint   `json:"user_level_rate"       ` // 折扣率百分比
	UserLevelTime      uint64 `json:"user_level_time"       ` // 修改时间
	UserLevelIsBuildin bool   `json:"user_level_is_buildin" ` // 系统内置(BOOL):0-否;1-是
}
