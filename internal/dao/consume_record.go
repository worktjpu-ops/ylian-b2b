package dao

import (
	"yinglianai.com/internal/dao/global"
	"yinglianai.com/internal/dao/internal"
	"yinglianai.com/internal/model/entity"
)

// internalConsumeRecordDao is internal type for wrapping internal DAO implements.
type internalConsumeRecordDao = *internal.ConsumeRecordDao

// internalConsumeRecordWrapper is an internal type alias for wrapping the common functionality.
type internalConsumeRecordWrapper = *global.CommonWrapper[*entity.ConsumeRecord]

// consumeRecordDao is the data access object for table pay_consume_record.
// You can define custom methods on it to extend its functionality as you wish.
type consumeRecordDao struct {
	internalConsumeRecordDao
	internalConsumeRecordWrapper
}

var (
	consumeRecord        = internal.NewConsumeRecordDao()
	consumeRecordWrapper = &global.CommonWrapper[*entity.ConsumeRecord]{
		IDBWrapper: consumeRecord,
		Pri:        consumeRecord.Columns().ConsumeRecordId,
	}
	// ConsumeRecord is globally public accessible object for table pay_consume_record operations.
	ConsumeRecord = consumeRecordDao{
		consumeRecord,
		consumeRecordWrapper,
	}
)

// Fill with you ideas below.
