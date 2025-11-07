package internal

import (
	"context"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
)

// ProductBaseDao is the data access object for table pt_product_base.
type ProductBaseDao struct {
	table   string             // table is the underlying table name of the DAO.
	group   string             // group is the database configuration group name of current DAO.
	columns ProductBaseColumns // columns contains all the column names of Table for convenient usage.
}

// ProductBaseColumns defines and stores column names for table pt_product_base.
type ProductBaseColumns struct {
	ProductId             string // 产品编号
	ProductNumber         string // SPU货号:货号
	ProductName           string // 产品名称
	ProductTips           string // 商品卖点:商品广告词
	StoreId               string // 店铺编号
	ProductImage          string // 商品主图
	ProductVideo          string // 产品视频
	TransportTypeId       string // 选择售卖区域:完成售卖区域及运费设置
	ProductBuyLimit       string // 每人限购
	ProductCommissionRate string // 平台佣金比率
	PrimaryKey            string // 主键
}

// productBaseColumns holds the columns for table pt_product_base.
var productBaseColumns = ProductBaseColumns{
	ProductId:             "product_id",
	ProductNumber:         "product_number",
	ProductName:           "product_name",
	ProductTips:           "product_tips",
	StoreId:               "store_id",
	ProductImage:          "product_image",
	ProductVideo:          "product_video",
	TransportTypeId:       "transport_type_id",
	ProductBuyLimit:       "product_buy_limit",
	ProductCommissionRate: "product_commission_rate",
	PrimaryKey:            "product_id",
}

// NewProductBaseDao creates and returns a new DAO object for table data access.
func NewProductBaseDao() *ProductBaseDao {
	return &ProductBaseDao{
		group:   "pt",
		table:   "pt_product_base",
		columns: productBaseColumns,
	}
}

// DB retrieves and returns the underlying raw database management object of current DAO.
func (dao *ProductBaseDao) DB() gdb.DB {
	return g.DB("default")
}

// Table returns the table name of current dao.
func (dao *ProductBaseDao) Table() string {
	return dao.table
}

// Columns returns all column names of current dao.
func (dao *ProductBaseDao) Columns() ProductBaseColumns {
	return dao.columns
}

// Group returns the configuration group name of database of current dao.
func (dao *ProductBaseDao) Group() string {
	return dao.group
}

// Ctx creates and returns the Model for current DAO, It automatically sets the context for current operation.
func (dao *ProductBaseDao) Ctx(ctx context.Context) *gdb.Model {
	return dao.DB().Model(dao.table).Safe().Ctx(ctx)
}

// Transaction wraps the transaction logic using function f.
// It rollbacks the transaction and returns the error from function f if it returns non-nil error.
// It commits the transaction and returns nil if function f returns nil.
//
// Note that, you should not Commit or Rollback the transaction in function f
// as it is automatically handled by this function.
func (dao *ProductBaseDao) Transaction(ctx context.Context, f func(ctx context.Context, tx gdb.TX) error) (err error) {
	return dao.Ctx(ctx).Transaction(ctx, f)
}
