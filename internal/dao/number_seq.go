package dao

import (
	"yinglianai.com/internal/dao/internal"
)

// internalNumberSeqDao is internal type for wrapping internal DAO implements.
type internalNumberSeqDao = *internal.NumberSeqDao

// numberSeqDao is the data access object for table sys_number_seq.
// You can define custom methods on it to extend its functionality as you wish.
type numberSeqDao struct {
	internalNumberSeqDao
}

var (
	// NumberSeq is globally public accessible object for table sys_number_seq operations.
	NumberSeq = numberSeqDao{
		internal.NewNumberSeqDao(),
	}
)

// Fill with you ideas below.
