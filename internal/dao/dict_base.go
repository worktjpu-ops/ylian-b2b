package dao

import (
	"yinglianai.com/internal/dao/internal"
)

// internalDictBaseDao is internal type for wrapping internal DAO implements.
type internalDictBaseDao = *internal.DictBaseDao

// dictBaseDao is the data access object for table sys_dict_base.
// You can define custom methods on it to extend its functionality as you wish.
type dictBaseDao struct {
	internalDictBaseDao
}

var (
	// DictBase is globally public accessible object for table sys_dict_base operations.
	DictBase = dictBaseDao{
		internal.NewDictBaseDao(),
	}
)

// Fill with you ideas below.
