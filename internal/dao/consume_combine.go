package dao

import (
	"yinglianai.com/internal/dao/internal"
)

// internalConsumeCombineDao is internal type for wrapping internal DAO implements.
type internalConsumeCombineDao = *internal.ConsumeCombineDao

// consumeCombineDao is the data access object for table pay_consume_combine.
// You can define custom methods on it to extend its functionality as you wish.
type consumeCombineDao struct {
	internalConsumeCombineDao
}

var (
	// ConsumeCombine is globally public accessible object for table pay_consume_combine operations.
	ConsumeCombine = consumeCombineDao{
		internal.NewConsumeCombineDao(),
	}
)

// Fill with you ideas below.
