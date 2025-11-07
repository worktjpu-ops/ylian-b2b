package dao

import (
	"yinglianai.com/internal/dao/internal"
)

// internalChainCodeDao is internal type for wrapping internal DAO implements.
type internalChainCodeDao = *internal.ChainCodeDao

// chainCodeDao is the data access object for table trade_chain_code.
// You can define custom methods on it to extend its functionality as you wish.
type chainCodeDao struct {
	internalChainCodeDao
}

var (
	// ChainCode is globally public accessible object for table trade_chain_code operations.
	ChainCode = chainCodeDao{
		internal.NewChainCodeDao(),
	}
)

// Fill with you ideas below.
