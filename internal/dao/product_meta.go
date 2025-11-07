package dao

import (
	"yinglianai.com/internal/dao/internal"
)

// internalProductMetaDao is internal type for wrapping internal DAO implements.
type internalProductMetaDao = *internal.ProductMetaDao

// productMetaDao is the data access object for table pt_product_meta.
// You can define custom methods on it to extend its functionality as you wish.
type productMetaDao struct {
	internalProductMetaDao
}

var (
	// ProductMeta is globally public accessible object for table pt_product_meta operations.
	ProductMeta = productMetaDao{
		internal.NewProductMetaDao(),
	}
)

// Fill with you ideas below.
