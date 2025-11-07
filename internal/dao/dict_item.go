package dao

import (
	"yinglianai.com/internal/dao/internal"
)

// internalDictItemDao is internal type for wrapping internal DAO implements.
type internalDictItemDao = *internal.DictItemDao

// dictItemDao is the data access object for table sys_dict_item.
// You can define custom methods on it to extend its functionality as you wish.
type dictItemDao struct {
	internalDictItemDao
}

var (
	// DictItem is globally public accessible object for table sys_dict_item operations.
	DictItem = dictItemDao{
		internal.NewDictItemDao(),
	}
)

// Fill with you ideas below.
