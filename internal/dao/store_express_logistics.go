package dao

import (
	"yinglianai.com/internal/dao/internal"
)

// internalStoreExpressLogisticsDao is internal type for wrapping internal DAO implements.
type internalStoreExpressLogisticsDao = *internal.StoreExpressLogisticsDao

// storeExpressLogisticsDao is the data access object for table shop_store_express_logistics.
// You can define custom methods on it to extend its functionality as you wish.
type storeExpressLogisticsDao struct {
	internalStoreExpressLogisticsDao
}

var (
	// StoreExpressLogistics is globally public accessible object for table shop_store_express_logistics operations.
	StoreExpressLogistics = storeExpressLogisticsDao{
		internal.NewStoreExpressLogisticsDao(),
	}
)

// Fill with you ideas below.
