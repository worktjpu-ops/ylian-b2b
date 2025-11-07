package dao

import (
	"yinglianai.com/internal/dao/internal"
)

// internalProductBrandDao is internal type for wrapping internal DAO implements.
type internalProductBrandDao = *internal.ProductBrandDao

// productBrandDao is the data access object for table pt_product_brand.
// You can define custom methods on it to extend its functionality as you wish.
type productBrandDao struct {
	internalProductBrandDao
}

var (
	// ProductBrand is globally public accessible object for table pt_product_brand operations.
	ProductBrand = productBrandDao{
		internal.NewProductBrandDao(),
	}
)

// Fill with you ideas below.
