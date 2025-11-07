package dao

import (
	"yinglianai.com/internal/dao/internal"
)

// internalAccessHistoryDao is internal type for wrapping internal DAO implements.
type internalAccessHistoryDao = *internal.AccessHistoryDao

// accessHistoryDao is the data access object for table sys_access_history.
// You can define custom methods on it to extend its functionality as you wish.
type accessHistoryDao struct {
	internalAccessHistoryDao
}

var (
	// AccessHistory is globally public accessible object for table sys_access_history operations.
	AccessHistory = accessHistoryDao{
		internal.NewAccessHistoryDao(),
	}
)

// Fill with you ideas below.
