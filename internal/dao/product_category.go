package dao

import (
	"yinglianai.com/internal/dao/internal"
)

// internalProductCategoryDao is internal type for wrapping internal DAO implements.
type internalProductCategoryDao = *internal.ProductCategoryDao

// productCategoryDao is the data access object for table pt_product_category.
// You can define custom methods on it to extend its functionality as you wish.
type productCategoryDao struct {
	internalProductCategoryDao
}

var (
	// ProductCategory is globally public accessible object for table pt_product_category operations.
	ProductCategory = productCategoryDao{
		internal.NewProductCategoryDao(),
	}
)

// Fill with you ideas below.
