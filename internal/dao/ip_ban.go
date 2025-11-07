package dao

import (
	"yinglianai.com/internal/dao/internal"
)

// internalIpBanDao is internal type for wrapping internal DAO implements.
type internalIpBanDao = *internal.IpBanDao

// ipBanDao is the data access object for table sys_ip_ban.
// You can define custom methods on it to extend its functionality as you wish.
type ipBanDao struct {
	internalIpBanDao
}

var (
	// IpBan is globally public accessible object for table sys_ip_ban operations.
	IpBan = ipBanDao{
		internal.NewIpBanDao(),
	}
)

// Fill with you ideas below.
