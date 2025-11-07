package dao

import (
	"yinglianai.com/internal/dao/global"
	"yinglianai.com/internal/dao/internal"
	"yinglianai.com/internal/model/entity"
)

// internalWarehouseBaseDao is internal type for wrapping internal DAO implements.
type internalWarehouseBaseDao = *internal.WarehouseBaseDao

// internalWarehouseBaseWrapper is an internal type alias for wrapping the common functionality.
type internalWarehouseBaseWrapper = *global.CommonWrapper[*entity.WarehouseBase]

// warehouseBaseDao is the data access object for table invoicing_warehouse_base.
// You can define custom methods on it to extend its functionality as you wish.
type warehouseBaseDao struct {
	internalWarehouseBaseDao
	internalWarehouseBaseWrapper
}

var (
	warehouseBase        = internal.NewWarehouseBaseDao()
	warehouseBaseWrapper = &global.CommonWrapper[*entity.WarehouseBase]{
		IDBWrapper: warehouseBase,
		Pri:        warehouseBase.Columns().Id,
	}
	// WarehouseBase is globally public accessible object for table invoicing_warehouse_base operations.
	WarehouseBase = warehouseBaseDao{
		warehouseBase,
		warehouseBaseWrapper,
	}
)
