package dao

import (
	"yinglianai.com/internal/dao/internal"
)

// internalProductInfoDao is internal type for wrapping internal DAO implements.
type internalProductInfoDao = *internal.ProductInfoDao

// productInfoDao is the data access object for table pt_product_info.
// You can define custom methods on it to extend its functionality as you wish.
type productInfoDao struct {
	internalProductInfoDao
}

var (
	// ProductInfo is globally public accessible object for table pt_product_info operations.
	ProductInfo = productInfoDao{
		internal.NewProductInfoDao(),
	}
)

// Fill with you ideas below.
