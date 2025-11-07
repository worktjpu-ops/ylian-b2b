package dao

import (
	"yinglianai.com/internal/dao/internal"
)

// internalLogErrorDao is internal type for wrapping internal DAO implements.
type internalLogErrorDao = *internal.LogErrorDao

// logErrorDao is the data access object for table sys_log_error.
// You can define custom methods on it to extend its functionality as you wish.
type logErrorDao struct {
	internalLogErrorDao
}

var (
	// LogError is globally public accessible object for table sys_log_error operations.
	LogError = logErrorDao{
		internal.NewLogErrorDao(),
	}
)

// Fill with you ideas below.
