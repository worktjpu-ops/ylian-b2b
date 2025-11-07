package dao

import (
	"yinglianai.com/internal/dao/global"
	"yinglianai.com/internal/dao/internal"
	"yinglianai.com/internal/model/entity"
)

// internalStockBillItemDao is internal type for wrapping internal DAO implements.
type internalStockBillItemDao = *internal.StockBillItemDao

// internalStockBillItemWrapper is an internal type alias for wrapping the common functionality.
type internalStockBillItemWrapper = *global.CommonWrapper[*entity.StockBillItem]

// stockBillItemDao is the data access object for table invoicing_stock_bill_item.
// You can define custom methods on it to extend its functionality as you wish.
type stockBillItemDao struct {
	internalStockBillItemDao
	internalStockBillItemWrapper
}

var (
	stockBillItem        = internal.NewStockBillItemDao()
	stockBillItemWrapper = &global.CommonWrapper[*entity.StockBillItem]{
		IDBWrapper: stockBillItem,
		Pri:        stockBillItem.Columns().StockBillItemId,
	}
	// StockBillItem is globally public accessible object for table invoicing_stock_bill_item operations.
	StockBillItem = stockBillItemDao{
		stockBillItem,
		stockBillItemWrapper,
	}
)
