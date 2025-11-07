package dao

import (
	"yinglianai.com/internal/dao/global"
	"yinglianai.com/internal/dao/internal"
	"yinglianai.com/internal/model/entity"
)

// internalWarehouseItemDao is internal type for wrapping internal DAO implements.
type internalWarehouseItemDao = *internal.WarehouseItemDao

// internalWarehouseItemWrapper is an internal type alias for wrapping the common functionality.
type internalWarehouseItemWrapper = *global.CommonWrapper[*entity.WarehouseItem]

// warehouseItemDao is the data access object for table invoicing_warehouse_item.
// You can define custom methods on it to extend its functionality as you wish.
type warehouseItemDao struct {
	internalWarehouseItemDao
	internalWarehouseItemWrapper
}

var (
	warehouseItem        = internal.NewWarehouseItemDao()
	warehouseItemWrapper = &global.CommonWrapper[*entity.WarehouseItem]{
		IDBWrapper: warehouseItem,
		Pri:        warehouseItem.Columns().Id,
	}
	// WarehouseItem is globally public accessible object for table invoicing_warehouse_item operations.
	WarehouseItem = warehouseItemDao{
		warehouseItem,
		warehouseItemWrapper,
	}
)
