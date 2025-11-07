package dao

import (
	"yinglianai.com/internal/dao/global"
	"yinglianai.com/internal/dao/internal"
	"yinglianai.com/internal/model/entity"
)

// internalConsumeDepositDao is internal type for wrapping internal DAO implements.
type internalConsumeDepositDao = *internal.ConsumeDepositDao

// internalConsumeDepositWrapper is an internal type alias for wrapping the common functionality.
type internalConsumeDepositWrapper = *global.CommonWrapper[*entity.ConsumeDeposit]

// consumeDepositDao is the data access object for table pay_consume_deposit.
// You can define custom methods on it to extend its functionality as you wish.
type consumeDepositDao struct {
	internalConsumeDepositDao
	internalConsumeDepositWrapper
}

var (
	consumeDeposit        = internal.NewConsumeDepositDao()
	consumeDepositWrapper = &global.CommonWrapper[*entity.ConsumeDeposit]{
		IDBWrapper: consumeDeposit,
		Pri:        consumeDeposit.Columns().DepositId,
	}
	// ConsumeDeposit is globally public accessible object for table pay_consume_deposit operations.
	ConsumeDeposit = consumeDepositDao{
		consumeDeposit,
		consumeDepositWrapper,
	}
)

// Fill with you ideas below.
