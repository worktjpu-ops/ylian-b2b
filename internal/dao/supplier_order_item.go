package dao

import (
	"yinglianai.com/internal/dao/global"
	"yinglianai.com/internal/dao/internal"
	"yinglianai.com/internal/model/entity"
)

// internalSupplyOrderItemDao is internal type for wrapping internal DAO implements.
type internalSupplyOrderItemDao = *internal.SupplierOrderItemDao

// internalSupplyOrderItemWrapper is an internal type alias for wrapping the common functionality.
type internalSupplyOrderItemWrapper = *global.CommonWrapper[*entity.SupplierOrderItem]

// supplyOrderItemDao is the data access object for table stock_supply_order_item.
// You can define custom methods on it to extend its functionality as you wish.
type supplyOrderItemDao struct {
	internalSupplyOrderItemDao
	internalSupplyOrderItemWrapper
}

var (
	supplierOrderItem        = internal.NewSupplierOrderItemDao()
	supplierOrderItemWrapper = &global.CommonWrapper[*entity.SupplierOrderItem]{
		IDBWrapper: supplierOrderItem,
		Pri:        supplierOrderItem.Columns().OrderItemId,
	}
	// SupplierOrderItem is globally public accessible object for table stock_supply_order_item operations.
	SupplierOrderItem = supplyOrderItemDao{
		supplierOrderItem, supplierOrderItemWrapper,
	}
)

// Fill with you ideas below.
