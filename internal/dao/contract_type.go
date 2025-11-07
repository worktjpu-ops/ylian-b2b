package dao

import (
	"yinglianai.com/internal/dao/internal"
)

// internalContractTypeDao is internal type for wrapping internal DAO implements.
type internalContractTypeDao = *internal.ContractTypeDao

// contractTypeDao is the data access object for table sys_contract_type.
// You can define custom methods on it to extend its functionality as you wish.
type contractTypeDao struct {
	internalContractTypeDao
}

var (
	// ContractType is globally public accessible object for table sys_contract_type operations.
	ContractType = contractTypeDao{
		internal.NewContractTypeDao(),
	}
)

// Fill with you ideas below.
