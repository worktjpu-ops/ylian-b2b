package dao

import (
	"yinglianai.com/internal/dao/global"
	"yinglianai.com/internal/dao/internal"
	"yinglianai.com/internal/model/entity"
)

// internalLogActionDao is internal type for wrapping internal DAO implements.
type internalLogActionDao = *internal.LogActionDao

// internalLogActionWrapper is an internal type alias for wrapping the common functionality.
type internalLogActionWrapper = *global.CommonWrapper[*entity.LogAction]

// logActionDao is the data access object for table sys_log_action.
// You can define custom methods on it to extend its functionality as you wish.
type logActionDao struct {
	internalLogActionDao
	internalLogActionWrapper
}

var (
	logAction        = internal.NewLogActionDao()
	logActionWrapper = &global.CommonWrapper[*entity.LogAction]{
		IDBWrapper: logAction,
		Pri:        logAction.Columns().LogId,
	}
	// LogAction is globally public accessible object for table sys_log_action operations.
	LogAction = logActionDao{
		logAction,
		logActionWrapper,
	}
)

// Fill with you ideas below.
