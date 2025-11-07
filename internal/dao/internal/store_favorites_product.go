// ==========================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// ==========================================================================

package internal

import (
	"context"
	"yinglianai.com/internal/model"
	"yinglianai.com/internal/model/do"
	"yinglianai.com/internal/model/entity"
	"yinglianai.com/utility/core/ml"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// StoreFavoritesProductDao is the data access object for table shop_store_favorites_product.
type StoreFavoritesProductDao struct {
	table   string                       // table is the underlying table name of the DAO.
	group   string                       // group is the database configuration group name of current DAO.
	columns StoreFavoritesProductColumns // columns contains all the column names of Table for convenient usage.
}

// StoreFavoritesProductColumns defines and stores column names for table shop_store_favorites_product.
type StoreFavoritesProductColumns struct {
	ProductId string // 商品编号
	StoreId   string // 门店编号
	CreatedAt string //
	UpdatedAt string //
}

// storeFavoritesProductColumns holds the columns for table shop_store_favorites_product.
var storeFavoritesProductColumns = StoreFavoritesProductColumns{
	ProductId: "product_id",
	StoreId:   "store_id",
	CreatedAt: "created_at",
	UpdatedAt: "updated_at",
}

// NewStoreFavoritesProductDao creates and returns a new DAO object for table data access.
func NewStoreFavoritesProductDao() *StoreFavoritesProductDao {
	return &StoreFavoritesProductDao{
		group:   "shop",
		table:   "shop_store_favorites_product",
		columns: storeFavoritesProductColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *StoreFavoritesProductDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *StoreFavoritesProductDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *StoreFavoritesProductDao) Columns() StoreFavoritesProductColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *StoreFavoritesProductDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *StoreFavoritesProductDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *StoreFavoritesProductDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}

// Remove 根据主键删除
func (dao *StoreFavoritesProductDao) Remove(ctx context.Context, storeId, productId any) (int64, error) {
	res, err := dao.Ctx(ctx).Where(dao.Columns().StoreId, storeId).Where(dao.Columns().ProductId, productId).Delete()
	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}

// Saves 批量保存
func (dao *StoreFavoritesProductDao) Saves(ctx context.Context, in []*do.StoreFavoritesProduct) (affected int64, err error) {

	res, err := dao.Ctx(ctx).Data(in).OnConflict(dao.Columns().StoreId, dao.Columns().ProductId).Save()

	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}

// Find 分页读取
func (dao *StoreFavoritesProductDao) Find(ctx context.Context, in *model.StoreFavoritesProductListInput) (out []*entity.StoreFavoritesProduct, err error) {
	var (
		m = dao.Ctx(ctx)
	)

	query := m.Where(in.Where).OmitNil()
	query = ml.BuildWhere(query, in.WhereLike, in.WhereExt)

	out = []*entity.StoreFavoritesProduct{}

	// 排序
	query = ml.BuildOrder(query, in.Sidx, in.Sort)
	if len(in.Order) > 0 {
		for _, it := range in.Order {
			query = ml.BuildOrder(query, it.Sidx, it.Sort)
		}
	}

	// 分页
	query = query.Page(in.Page, in.Size)

	// 对象转换
	if err := query.Scan(&out); err != nil {
		return out, err
	}

	return out, nil
}
