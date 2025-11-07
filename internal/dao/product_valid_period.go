package dao

import (
	"yinglianai.com/internal/dao/internal"
)

// internalProductValidPeriodDao is internal type for wrapping internal DAO implements.
type internalProductValidPeriodDao = *internal.ProductValidPeriodDao

// productValidPeriodDao is the data access object for table pt_product_valid_period.
// You can define custom methods on it to extend its functionality as you wish.
type productValidPeriodDao struct {
	internalProductValidPeriodDao
}

var (
	// ProductValidPeriod is globally public accessible object for table pt_product_valid_period operations.
	ProductValidPeriod = productValidPeriodDao{
		internal.NewProductValidPeriodDao(),
	}
)

// Fill with you ideas below.
