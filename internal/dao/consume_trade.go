package dao

import (
	"yinglianai.com/internal/dao/global"
	"yinglianai.com/internal/dao/internal"
	"yinglianai.com/internal/model/entity"
)

// internalConsumeTradeDao is internal type for wrapping internal DAO implements.
type internalConsumeTradeDao = *internal.ConsumeTradeDao

// internalConsumeTradeWrapper is an internal type alias for wrapping the common functionality.
type internalConsumeTradeWrapper = *global.CommonWrapper[*entity.ConsumeTrade]

// consumeTradeDao is the data access object for table pay_consume_trade.
// You can define custom methods on it to extend its functionality as you wish.
type consumeTradeDao struct {
	internalConsumeTradeDao
	internalConsumeTradeWrapper
}

var (
	consumeTrade        = internal.NewConsumeTradeDao()
	consumeTradeWrapper = &global.CommonWrapper[*entity.ConsumeTrade]{
		IDBWrapper: consumeTrade,
		Pri:        consumeTrade.Columns().ConsumeTradeId,
	}
	// ConsumeTrade is globally public accessible object for table pay_consume_trade operations.
	ConsumeTrade = consumeTradeDao{
		consumeTrade,
		consumeTradeWrapper,
	}
)

// Fill with you ideas below.
