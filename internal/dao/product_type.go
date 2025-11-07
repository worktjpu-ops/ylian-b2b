package dao

import (
	"yinglianai.com/internal/dao/internal"
)

// internalProductTypeDao is internal type for wrapping internal DAO implements.
type internalProductTypeDao = *internal.ProductTypeDao

// productTypeDao is the data access object for table pt_product_type.
// You can define custom methods on it to extend its functionality as you wish.
type productTypeDao struct {
	internalProductTypeDao
}

var (
	// ProductType is globally public accessible object for table pt_product_type operations.
	ProductType = productTypeDao{
		internal.NewProductTypeDao(),
	}
)

// Fill with you ideas below.
