package dao

import (
	"yinglianai.com/internal/dao/internal"
)

// internalCrontabBaseDao is internal type for wrapping internal DAO implements.
type internalCrontabBaseDao = *internal.CrontabBaseDao

// crontabBaseDao is the data access object for table sys_crontab_base.
// You can define custom methods on it to extend its functionality as you wish.
type crontabBaseDao struct {
	internalCrontabBaseDao
}

var (
	// CrontabBase is globally public accessible object for table sys_crontab_base operations.
	CrontabBase = crontabBaseDao{
		internal.NewCrontabBaseDao(),
	}
)

// Fill with you ideas below.
