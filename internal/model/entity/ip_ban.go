package entity

// IpBan is the golang structure for table ip_ban.
type IpBan struct {
	BanIp          string `json:"ban_ip"          ` // IP
	BanReason      string `json:"ban_reason"      ` // 原因
	BanUnlockTime  uint   `json:"ban_unlock_time" ` // 解锁时间
	BanLockTime    uint   `json:"ban_lock_time"   ` // 锁定时间
	BanAutorelease bool   `json:"ban_autorelease" ` // 自动打开(BOOL):1-自动解锁; 0-人工解锁
	BanStatus      uint   `json:"ban_status"      ` // 锁定状态(ENUM):1-锁定中; 2-已解锁
	BanType        uint   `json:"ban_type"        ` // 锁定类型(ENUM):1-禁止访问; 2-禁止注册
}
