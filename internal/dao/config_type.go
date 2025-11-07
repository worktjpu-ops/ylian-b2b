package dao

import (
	"yinglianai.com/internal/dao/internal"
)

// internalConfigTypeDao is internal type for wrapping internal DAO implements.
type internalConfigTypeDao = *internal.ConfigTypeDao

// configTypeDao is the data access object for table sys_config_type.
// You can define custom methods on it to extend its functionality as you wish.
type configTypeDao struct {
	internalConfigTypeDao
}

var (
	// ConfigType is globally public accessible object for table sys_config_type operations.
	ConfigType = configTypeDao{
		internal.NewConfigTypeDao(),
	}
)

// Fill with you ideas below.
