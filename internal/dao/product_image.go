package dao

import (
	"yinglianai.com/internal/dao/internal"
)

// internalProductImageDao is internal type for wrapping internal DAO implements.
type internalProductImageDao = *internal.ProductImageDao

// productImageDao is the data access object for table pt_product_image.
// You can define custom methods on it to extend its functionality as you wish.
type productImageDao struct {
	internalProductImageDao
}

var (
	// ProductImage is globally public accessible object for table pt_product_image operations.
	ProductImage = productImageDao{
		internal.NewProductImageDao(),
	}
)

// Fill with you ideas below.
