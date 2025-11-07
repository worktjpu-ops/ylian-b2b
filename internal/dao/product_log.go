package dao

import (
	"yinglianai.com/internal/dao/internal"
)

// internalProductLogDao is internal type for wrapping internal DAO implements.
type internalProductLogDao = *internal.ProductLogDao

// productLogDao is the data access object for table pt_product_log.
// You can define custom methods on it to extend its functionality as you wish.
type productLogDao struct {
	internalProductLogDao
}

var (
	// ProductLog is globally public accessible object for table pt_product_log operations.
	ProductLog = productLogDao{
		internal.NewProductLogDao(),
	}
)

// Fill with you ideas below.
