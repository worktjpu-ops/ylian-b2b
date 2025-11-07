package dao

import (
	"context"

	"yinglianai.com/internal/dao/global"
	"yinglianai.com/internal/dao/internal"
	"yinglianai.com/internal/model/entity"
)

// internalStockBillDao is internal type for wrapping internal DAO implements.
type internalStockBillDao = *internal.StockBillDao

// internalStockBillWrapper is an internal type alias for wrapping the common functionality.
type internalStockBillWrapper = *global.CommonWrapper[*entity.StockBill]

// stockBillDao is the data access object for table invoicing_stock_bill.
// You can define custom methods on it to extend its functionality as you wish.
type stockBillDao struct {
	internalStockBillDao
	internalStockBillWrapper
}

var (
	stockBill        = internal.NewStockBillDao()
	stockBillWrapper = &global.CommonWrapper[*entity.StockBill]{IDBWrapper: stockBill, Pri: stockBill.Columns().StockBillId}

	// StockBill is globally public accessible object for table invoicing_stock_bill operations.
	StockBill = stockBillDao{
		stockBill,
		stockBillWrapper,
	}
)

// Add 新增一条或多条记录
func (w *stockBillDao) Add(ctx context.Context, data any) (lastInsertId int64, err error) {
	_, err = w.Ctx(ctx).OmitNil().Insert(data)
	return 0, err
}

// Save 保存一条或多条数据
func (w *stockBillDao) Save(ctx context.Context, data any) (affected int64, err error) {
	res, err := w.Ctx(ctx).OmitNil().OnConflict(w.Columns().StockBillId).Save(data)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}
